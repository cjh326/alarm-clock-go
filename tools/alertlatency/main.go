//go:build windows

// alertlatency 实测弹框进程从启动到窗口出现/完全显示的延迟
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
)

func findWin(title string) uintptr {
	tptr, _ := windows.UTF16PtrFromString(title)
	h, _, _ := pFindWindow.Call(0, uintptr(unsafe.Pointer(tptr)))
	return h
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
		var windowAt, visibleAt time.Time
		for time.Since(t0) < 15*time.Second {
			if windowAt.IsZero() {
				if h := findWin("ALERT_FULLSCREEN"); h != 0 {
					windowAt = time.Now()
				}
			} else {
				h := findWin("ALERT_FULLSCREEN")
				vis, _, _ := pIsWinVis.Call(h)
				if vis != 0 {
					visibleAt = time.Now()
					break
				}
			}
			time.Sleep(15 * time.Millisecond)
		}
		fmt.Printf("第%d轮: 窗口创建 %v | 窗口可见 %v\n",
			i+1,
			windowAt.Sub(t0).Round(time.Millisecond),
			visibleAt.Sub(t0).Round(time.Millisecond))
		// 只关掉弹框子进程（不能按 exe 名杀，会连主程序一起杀）
		time.Sleep(300 * time.Millisecond)
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		time.Sleep(800 * time.Millisecond)
	}
}
