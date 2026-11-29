package main

import (
	"context"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// alertParams 弹框参数（从命令行解析）
type alertParams struct {
	ID        string
	Title     string
	Note      string
	MusicPath string
	Volume    float64
}

// AlertController 暴露给提醒窗口前端的绑定
type AlertController struct {
	ctx    context.Context
	params *alertParams
}

func (c *AlertController) onStartup(ctx context.Context) {
	c.ctx = ctx
	// 全屏置顶兜底：无边框全屏外，再置顶一次防止被压到任务栏下
	go func() {
		time.Sleep(500 * time.Millisecond)
		setTopmost("ALERT_FULLSCREEN")
	}()
}

func (c *AlertController) Info() map[string]string {
	return map[string]string{
		"id":    c.params.ID,
		"title": c.params.Title,
		"note":  c.params.Note,
	}
}

// Quit 停止音乐并退出弹框
func (c *AlertController) Quit() {
	stopAlertMusic()
	runtime.Quit(c.ctx)
}

func startAlertWindow(p *alertParams) {
	ctl := &AlertController{params: p}
	initAlertAudio(p) // 先起音乐，再开窗口
	err := wails.Run(&options.App{
		Title:            "ALERT_FULLSCREEN",
		Width:            1280,
		Height:           800,
		Frameless:        true,
		WindowStartState: options.Fullscreen,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 24, G: 22, B: 20, A: 255},
		OnStartup:        ctl.onStartup,
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
		Bind: []interface{}{ctl},
	})
	if err != nil {
		// 窗口失败也把音乐停掉，别让后台一直响
		stopAlertMusic()
	}
}
