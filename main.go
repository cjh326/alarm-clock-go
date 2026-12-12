package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed assets/default_alarm.wav
var defaultAlarmWAV []byte

//go:embed assets/piano.wav assets/water.wav assets/bird.wav
//go:embed assets/chime.wav assets/rain.wav assets/wave.wav
//go:embed assets/marimba.wav assets/musicbox.wav
var builtinAudioFS embed.FS

//go:embed assets/tray.png
var trayIconPNG []byte

//go:embed build/windows/icon.ico
var appIconICO []byte

func main() {
	// 全屏提醒弹框模式：由主程序带参数二次启动，独立进程
	if len(os.Args) > 1 && os.Args[1] == "--alert" {
		runAlert(os.Args[2:])
		return
	}

	// 桌面倒计时挂件模式：主窗口最小化时二次启动的小窗口，独立进程
	if len(os.Args) > 1 && os.Args[1] == "--cdwidget" {
		runCdWidget(os.Args[2:])
		return
	}

	// 单实例保护：已在运行则唤起已有窗口到前台；占锁但窗口已没了（僵尸实例）则杀掉后正常启动
	if !acquireSingleInstance() {
		if activateExisting() {
			return // 已有活实例：唤起窗口即可
		}
		killStaleInstances()
		time.Sleep(800 * time.Millisecond)
	}

	app := NewApp()
	err := wails.Run(&options.App{
		Title:            "定时闹钟GO",
		Width:            1040,
		Height:           720,
		MinWidth:         900,
		MinHeight:        620,
		Frameless:        true,
		WindowStartState: options.Maximised,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 247, G: 244, B: 237, A: 255},
		OnStartup:     app.startup,
		OnDomReady:    app.domReady,
		OnBeforeClose: app.beforeClose,
		OnShutdown:    app.onShutdown,
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
		Bind: []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}

// runAlert 解析弹框参数并启动全屏提醒窗口
func runAlert(args []string) {
	a := &alertParams{}
	for _, s := range args {
		kv := strings.SplitN(strings.TrimPrefix(s, "--"), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "title":
			a.Title = kv[1]
		case "note":
			a.Note = kv[1]
		case "music":
			a.MusicPath = kv[1]
		case "volume":
			a.Volume = parseFloatSafe(kv[1], 0.8)
		case "theme":
			a.Theme = kv[1]
		case "bg":
			a.BgPath = kv[1]
		case "accent":
			a.Accent = kv[1]
		case "autostop":
			n := 0
			if _, err := fmt.Sscanf(kv[1], "%d", &n); err == nil {
				a.AutoStopMin = n
			}
		case "snooze":
			n := 0
			if _, err := fmt.Sscanf(kv[1], "%d", &n); err == nil {
				a.SnoozeMin = n
			}
		case "snoozemax":
			n := 0
			if _, err := fmt.Sscanf(kv[1], "%d", &n); err == nil {
				a.SnoozeMax = n
			}
		case "snoozecount":
			n := 0
			if _, err := fmt.Sscanf(kv[1], "%d", &n); err == nil {
				a.SnoozeCount = n
			}
		case "nosnooze":
			a.NoSnooze = true
		}
	}
	if a.Title == "" {
		a.Title = "闹钟提醒"
	}
	startAlertWindow(a)
}
