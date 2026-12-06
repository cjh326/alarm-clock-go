//go:build windows

package main

import (
	"syscall"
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

	kernel32    = windows.NewLazySystemDLL("kernel32.dll")
	pCreateMutx = kernel32.NewProc("CreateMutexW")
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

// activateExisting 唤起已运行实例的主窗口（第二实例双击 exe 时调用）
func activateExisting() {
	hwnd := findWindowByTitle("定时闹钟GO")
	if hwnd == 0 {
		return
	}
	pShowWindow.Call(hwnd, 9) // SW_RESTORE（对托盘隐藏的窗口同样有效）
	pSetForeground.Call(hwnd)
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
