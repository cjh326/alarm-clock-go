//go:build windows

package main

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32        = windows.NewLazySystemDLL("user32.dll")
	pFindWindow   = user32.NewProc("FindWindowW")
	pSetWindowPos = user32.NewProc("SetWindowPos")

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
func setTopmost(title string) {
	tptr, _ := windows.UTF16PtrFromString(title)
	hwnd, _, _ := pFindWindow.Call(0, uintptr(unsafe.Pointer(tptr)))
	if hwnd != 0 {
		// HWND_TOPMOST=-1, SWP_NOMOVE|SWP_NOSIZE|SWP_SHOWWINDOW = 0x1|0x2|0x40
		pSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, 0x0001|0x0002|0x0040)
	}
}
