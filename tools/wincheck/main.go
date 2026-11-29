//go:build windows

package main

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32       = windows.NewLazySystemDLL("user32.dll")
	pFindWindow  = user32.NewProc("FindWindowW")
	pIsZoomed    = user32.NewProc("IsZoomed")
	pGetWindowRe = user32.NewProc("GetWindowRect")
)

type rect struct{ L, T, R, B int32 }

func main() {
	title, _ := windows.UTF16PtrFromString("定时闹钟GO")
	hwnd, _, _ := pFindWindow.Call(0, uintptr(unsafe.Pointer(title)))
	if hwnd == 0 {
		fmt.Println("未找到窗口")
		return
	}
	zoomed, _, _ := pIsZoomed.Call(hwnd)
	var r rect
	pGetWindowRe.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	fmt.Printf("hwnd=%d IsMaximized=%v rect=(%d,%d)-(%d,%d) size=%dx%d\n",
		hwnd, zoomed != 0, r.L, r.T, r.R, r.B, r.R-r.L, r.B-r.T)
}
