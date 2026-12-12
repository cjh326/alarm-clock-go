//go:build windows

package main

import (
	"os"
	"path/filepath"
	goruntime "runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32         = windows.NewLazySystemDLL("user32.dll")
	pFindWindow    = user32.NewProc("FindWindowW")
	pSetWindowPos  = user32.NewProc("SetWindowPos")
	pShowWindow    = user32.NewProc("ShowWindow")
	pSetForeground = user32.NewProc("SetForegroundWindow")
	pIsZoomed      = user32.NewProc("IsZoomed")
	pGetWindowRect = user32.NewProc("GetWindowRect")

	kernel32      = windows.NewLazySystemDLL("kernel32.dll")
	pCreateMutx   = kernel32.NewProc("CreateMutexW")
	pCloseHandle  = kernel32.NewProc("CloseHandle")

	pCreateWaitableTimer = kernel32.NewProc("CreateWaitableTimerW")
	pSetWaitableTimer    = kernel32.NewProc("SetWaitableTimerW")
	pCancelWaitableTimer = kernel32.NewProc("CancelWaitableTimer")
	pWaitForSingleObject = kernel32.NewProc("WaitForSingleObject")

	pSetThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
)

// acquireSingleInstance 单实例保护
func acquireSingleInstance() bool {
	name, _ := windows.UTF16PtrFromString("Local\\AlarmClockGO-Mutex")
	h, _, err := pCreateMutx.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return false
	}
	// ERROR_ALREADY_EXISTS = 183
	if errno, ok := err.(syscall.Errno); ok && errno == 183 {
		return false
	}
	return true
}

// setTopmost 把指定标题的窗口置顶（HWND_TOPMOST）
// 返回是否成功找到窗口并执行置顶（找不到返回 false，调用方可重试）
func setTopmost(title string) bool {
	hwnd := findWindowByTitle(title)
	if hwnd != 0 {
		// HWND_TOPMOST=-1, SWP_NOMOVE|SWP_NOSIZE|SWP_SHOWWINDOW = 0x1|0x2|0x40
		pSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, 0x0001|0x0002|0x0040)
		return true
	}
	return false
}

func findWindowByTitle(title string) uintptr {
	tptr, _ := windows.UTF16PtrFromString(title)
	hwnd, _, _ := pFindWindow.Call(0, uintptr(unsafe.Pointer(tptr)))
	return hwnd
}

// activateExisting 唤起已运行实例的主窗口（第二实例双击 exe 时调用）。
// 找到窗口（含托盘隐藏的）返回 true；找不到返回 false → 占锁的大概率是僵尸实例
func activateExisting() bool {
	hwnd := findWindowByTitle("定时闹钟GO")
	if hwnd == 0 {
		return false
	}
	pShowWindow.Call(hwnd, 9) // SW_RESTORE（对托盘隐藏的窗口同样有效）
	pSetForeground.Call(hwnd)
	return true
}

// PROCESSENTRY32W 进程快照条目（Toolhelp32）
type processEntry32W struct {
	dwSize              uint32
	cntUsage            uint32
	th32ProcessID       uint32
	th32DefaultHeapID   uintptr
	th32ModuleID        uint32
	cntThreads          uint32
	th32ParentProcessID uint32
	pcPriClassBase      int32
	dwFlags             uint32
	szExeFile           [260]uint16
}

var (
	pCreateToolhelpSnapshot = kernel32.NewProc("CreateToolhelp32Snapshot")
	pProcess32FirstW        = kernel32.NewProc("Process32FirstW")
	pProcess32NextW         = kernel32.NewProc("Process32NextW")
)

// killStaleInstances 杀掉占着单实例锁的僵尸实例（窗口已销毁但进程还在，
// 内存里是老数据、会偷偷覆盖数据文件）。按 exe 文件名精确匹配并排除自身
func killStaleInstances() {
	selfName := ""
	if exe, err := os.Executable(); err == nil {
		selfName = filepath.Base(exe)
	}
	if selfName == "" {
		return
	}
	const th32csSnapProcess = 0x2
	snap, _, _ := pCreateToolhelpSnapshot.Call(th32csSnapProcess, 0)
	if snap == 0 || snap == ^uintptr(0) { // INVALID_HANDLE_VALUE
		return
	}
	defer pCloseHandle.Call(snap)
	var pe processEntry32W
	pe.dwSize = uint32(unsafe.Sizeof(pe))
	selfPID := uint32(os.Getpid())
	if r, _, _ := pProcess32FirstW.Call(snap, uintptr(unsafe.Pointer(&pe))); r != 0 {
		for {
			name := windows.UTF16ToString(pe.szExeFile[:])
			if name == selfName && pe.th32ProcessID != selfPID {
				if h, err := windows.OpenProcess(0x0001, false, pe.th32ProcessID); err == nil && h != 0 { // PROCESS_TERMINATE
					_ = windows.TerminateProcess(h, 1)
					_ = windows.CloseHandle(h)
				}
			}
			if r, _, _ := pProcess32NextW.Call(snap, uintptr(unsafe.Pointer(&pe))); r == 0 {
				break
			}
		}
	}
}

// maximizeWindowByTitle 用 Win32 ShowWindow(SW_MAXIMIZE) 强制最大化指定标题的窗口
// （Wails runtime.WindowMaximise 在无边框窗口上实测不生效，只能走系统 API）
func maximizeWindowByTitle(title string) {
	hwnd := findWindowByTitle(title)
	if hwnd != 0 {
		pShowWindow.Call(hwnd, 3) // SW_MAXIMIZE
	}
}

// isWindowZoomed 检查指定标题的窗口当前是否已最大化
func isWindowZoomed(title string) bool {
	hwnd := findWindowByTitle(title)
	if hwnd == 0 {
		return false
	}
	z, _, _ := pIsZoomed.Call(hwnd)
	return z != 0
}

// ---------- 睡眠唤醒 / 阻止睡眠 ----------

// setWakeTimer 创建并设置一次性唤醒定时器，到 t 时刻唤醒系统。
// 返回定时器句柄；失败返回 0。句柄用完（触发或取消后）无需显式关闭（进程内泄漏量固定）。
func setWakeTimer(t time.Time) uintptr {
	h, _, err := pCreateWaitableTimer.Call(0, 0, 0)
	if h == 0 {
		return 0
	}
	// due time：负数 = 相对时间，单位 100ns
	due := -(t.Sub(time.Now()).Milliseconds() * 10000)
	if due >= 0 {
		due = -1 // 至少 1 tick，防止过去时间报错
	}
	r, _, _ := pSetWaitableTimer.Call(h, uintptr(unsafe.Pointer(&due)), 0, 0, 0, 0)
	if r == 0 {
		_ = err
		return 0
	}
	return h
}

// cancelWakeTimer 取消唤醒定时器（等待前的计划变更时调用）
func cancelWakeTimer(h uintptr) {
	if h != 0 {
		pCancelWaitableTimer.Call(h)
	}
}

// waitWakeTimer 阻塞等待定时器触发（系统唤醒后返回 0=WAIT_OBJECT_0；错误返回其它值）
func waitWakeTimer(h uintptr) uintptr {
	r, _, _ := pWaitForSingleObject.Call(h, 0xFFFFFFFF) // INFINITE
	return r
}

// ES 常量（SetThreadExecutionState）
const (
	esContinuous       = 0x80000000
	esSystemRequired   = 0x00000001
	esDisplayRequired  = 0x00000002
)

// keepSystemAwake 让系统在响铃期间不睡眠（锁 dedicated 线程保持状态，进程退出自动恢复）
func keepSystemAwake(keep bool) {
	if keep {
		go func() {
			goruntime.LockOSThread()
			pSetThreadExecutionState.Call(esContinuous | esSystemRequired | esDisplayRequired)
			select {} // 该线程常驻，保证 ES_CONTINUOUS 状态一直有效
		}()
	} else {
		pSetThreadExecutionState.Call(esContinuous)
	}
}
