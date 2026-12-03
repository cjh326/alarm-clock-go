//go:build windows

// alertlatency 实测弹框进程从启动到窗口出现/内容就绪的延迟
// 内容就绪 = 前端渲染完成后把窗口标题改为 ALERT_READY
package main

import (
	"fmt"
	"os/exec"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32      = windows.NewLazySystemDLL("user32.dll")
	pFindWindow = user32.NewProc("FindWindowW")
	pIsWinVis   = user32.NewProc("IsWindowVisible")
	pGetTitle   = user32.NewProc("GetWindowTextW")
)

func findWin(title string) uintptr {
	tptr, _ := windows.UTF16PtrFromString(title)
	h, _, _ := pFindWindow.Call(0, uintptr(unsafe.Pointer(tptr)))
	return h
}

func winTitle(h uintptr) string {
	buf := make([]uint16, 64)
	n, _, _ := pGetTitle.Call(h, uintptr(unsafe.Pointer(&buf[0])), 64)
	return windows.UTF16ToString(buf[:n])
}

func main() {
	exe := `E:\DESK\软件\定时闹钟GO\build\bin\定时闹钟GO.exe`
	rounds := 3
	for i := 0; i < rounds; i++ {
		t0 := time.Now()
		cmd := exec.Command(exe, "--alert", "--title=延迟测试", "--note=measure", "--volume=0", "--theme=light")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Start(); err != nil {
			fmt.Println("启动失败:", err)
			return
		}
		var windowAt, visibleAt, readyAt time.Time
		var h uintptr
		for time.Since(t0) < 20*time.Second {
			// 缓存句柄：前端就绪后标题会改成 ALERT_READY，再按旧标题找就丢了
			if h == 0 {
				h = findWin("ALERT_FULLSCREEN")
				if h == 0 {
					time.Sleep(15 * time.Millisecond)
					continue
				}
			}
			if windowAt.IsZero() {
				windowAt = time.Now()
			}
			if visibleAt.IsZero() {
				if vis, _, _ := pIsWinVis.Call(h); vis != 0 {
					visibleAt = time.Now()
				}
			}
			// 标题变为 ALERT_READY = 前端内容渲染完成
			if winTitle(h) == "ALERT_READY" {
				if visibleAt.IsZero() {
					visibleAt = time.Now()
				}
				readyAt = time.Now()
				break
			}
			time.Sleep(15 * time.Millisecond)
		}
		fmt.Printf("第%d轮: 窗口创建 %v | 窗口可见 %v | 内容就绪 %v\n",
			i+1,
			windowAt.Sub(t0).Round(time.Millisecond),
			visibleAt.Sub(t0).Round(time.Millisecond),
			readyAt.Sub(t0).Round(time.Millisecond))
		// 只关掉弹框子进程（不能按 exe 名杀，会连主程序一起杀）
		time.Sleep(300 * time.Millisecond)
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		time.Sleep(800 * time.Millisecond)
	}
}
