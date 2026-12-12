//go:build windows

package main

import (
	goruntime "runtime"
	"time"
	"unsafe"
)

// ---------- 全局热键 ----------
// Ctrl+Alt+D = 快速 5 分钟倒计时（不切窗口也能用）。
// 热键注册失败（被其他软件占用）则静默放弃，不影响任何功能

var (
	procRegisterHotKey = user32.NewProc("RegisterHotKey")
	procGetMessageW    = user32.NewProc("GetMessageW")
	procPostQuitMessag = user32.NewProc("PostQuitMessage")
)

const (
	wmHotkey      = 0x0312
	modControlAlt = 0x0002 | 0x0001 // MOD_CONTROL | MOD_ALT
	hotkeyIDD     = 1               // Ctrl+Alt+D
)

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      [2]int32
}

func (a *App) startHotkeys() {
	goruntime.LockOSThread()
	defer goruntime.UnlockOSThread()
	// RegisterHotKey(0, id, MOD_CONTROL|MOD_ALT, 'D')
	r, _, _ := procRegisterHotKey.Call(0, hotkeyIDD, uintptr(modControlAlt), uintptr('D'))
	if r == 0 {
		return // 被占用，静默放弃
	}
	var m winMsg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if ret == 0 || ret == ^uintptr(0) { // WM_QUIT 或错误：退出循环
			return
		}
		if m.Message == wmHotkey && m.WParam == hotkeyIDD {
			if a.store != nil {
				a.StartCountdown(300, "快速倒计时")
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
}
