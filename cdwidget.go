package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ---------- 桌面倒计时挂件 ----------
// 主窗口最小化时由主进程二次启动的独立小窗口（与弹框同模式）。
// 倒计时列表以 JSON 传入（End 为 Unix 秒），挂件本地自算剩余时间，
// 主进程取消/新增倒计时时会杀掉本进程并按需重弹。

// cdWItem 挂件里的单个倒计时（主进程传来的 JSON）
type cdWItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	End   int64  `json:"end"`
	Total int64  `json:"total"`
}

// CdWidgetController 暴露给挂件窗口前端的绑定
type CdWidgetController struct {
	ctx    context.Context
	items  []cdWItem
	accent string
}

func (c *CdWidgetController) onStartup(ctx context.Context) {
	c.ctx = ctx
	// 恢复上次拖动到的位置（启动时窗口先在屏幕居中，有记录则移过去）
	if b, err := os.ReadFile(cdWidgetPosFile()); err == nil {
		var pos struct {
			X int `json:"x"`
			Y int `json:"y"`
		}
		if json.Unmarshal(b, &pos) == nil && (pos.X != 0 || pos.Y != 0) {
			go runtime.WindowSetPosition(ctx, pos.X, pos.Y)
		}
	}
	// 置顶兜底：窗口创建时机不可控，轮询重试直到找到（同弹框策略）
	go func() {
		for i := 0; i < 40; i++ {
			if setTopmost("CD_WIDGET") {
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
	}()
}

// onBeforeClose 退出前把当前窗口位置存盘，下次弹出回到同一位置
func (c *CdWidgetController) onBeforeClose(ctx context.Context) bool {
	saveCdWidgetPos()
	return true
}

// saveCdWidgetPos 保存挂件窗口当前位置（左上角坐标）
func saveCdWidgetPos() {
	if hwnd := findWindowByTitle("CD_WIDGET"); hwnd != 0 {
		var rect [4]int32 // left, top, right, bottom
		if r, _, _ := pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect))); r != 0 {
			pos := map[string]int{"x": int(rect[0]), "y": int(rect[1])}
			if b, err := json.Marshal(pos); err == nil {
				_ = os.WriteFile(cdWidgetPosFile(), b, 0644)
			}
		}
	}
}

// cdWidgetPosFile 挂件窗口位置记忆文件
func cdWidgetPosFile() string { return filepath.Join(dataDir(), "cdwidget-pos.json") }

// Info 挂件参数：倒计时列表（End 为 Unix 秒）+ 主题色
func (c *CdWidgetController) Info() map[string]interface{} {
	return map[string]interface{}{
		"items":  c.items,
		"accent": c.accent,
	}
}

// Close 用户点挂件上的关闭按钮：只关挂件，倒计时继续（主进程据 cdWidgetClosed 不再自动弹）
func (c *CdWidgetController) Close() {
	saveCdWidgetPos() // os.Exit 兜底不走 OnBeforeClose，位置在这里先存
	runtime.Quit(c.ctx)
	// 兜底：独立窗口进程个别情况下 runtime.Quit 退不干净，
	// 800ms 后还没退出就强制结束，保证点 × 一定关得掉
	go func() {
		time.Sleep(800 * time.Millisecond)
		os.Exit(0)
	}()
}

// CancelItem 挂件上快捷取消某个倒计时：写命令文件由主进程秒级处理，本地乐观移除
func (c *CdWidgetController) CancelItem(id string) {
	writeCdCmd("cancel", id, 0, "")
}

// More 挂件归零后的「再来 N 分钟」：新建一个同标题倒计时
func (c *CdWidgetController) More(minutes int, title string) {
	if minutes <= 0 {
		minutes = 5
	}
	writeCdCmd("snooze", "", minutes, title)
}

// runCdWidget 解析挂件参数并启动小窗口（屏幕居中）
func runCdWidget(args []string) {
	c := &CdWidgetController{}
	for _, s := range args {
		kv := strings.SplitN(strings.TrimPrefix(s, "--"), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "items":
			_ = json.Unmarshal([]byte(kv[1]), &c.items)
		case "accent":
			c.accent = kv[1]
		}
	}
	if len(c.items) == 0 {
		return // 没有有效倒计时直接退出，不留空窗口
	}
	_ = wails.Run(&options.App{
		Title:       "CD_WIDGET",
		Width:       250,
		Height:      350,
		Frameless:   true,
		AlwaysOnTop: true,
		AssetServer: &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 251, G: 250, B: 248, A: 255},
		OnStartup:     c.onStartup,
		OnBeforeClose: c.onBeforeClose,
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
		Bind: []interface{}{c},
	})
}
