package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// alertParams 弹框参数（从命令行解析）
type alertParams struct {
	ID          string
	Title       string
	Note        string
	MusicPath   string
	Volume      float64
	Theme       string // light / dark / vermilion / mint，弹框 UI 跟随主界面皮肤
	BgPath      string // 自定义背景文件（图片或视频）；空=跟随主题光晕背景
	Accent      string // 自定义主题色（#RRGGBB）；空=跟随皮肤默认
	AutoStopMin int    // 响铃自动停分钟数；-1=不限
	SnoozeMin   int    // 贪睡间隔分钟（0 视为 5）
	SnoozeMax   int    // 贪睡次数上限；0=不限
	SnoozeCount int    // 已贪睡次数（贪睡重排时主进程传入）
	NoSnooze    bool   // 禁用贪睡（倒数日等一次性提醒：不显示「再睡」按钮）
}

// AlertController 暴露给提醒窗口前端的绑定
type AlertController struct {
	ctx        context.Context
	params     *alertParams
	startAudio sync.Once // 内容就绪才起播，只放行第一次 Ready
}

func (c *AlertController) onStartup(ctx context.Context) {
	c.ctx = ctx
	// 全屏置顶兜底：无边框全屏外，再置顶一次防止被压到任务栏下。
	// 窗口创建时机不可控（WebView2 初始化有快有慢），单次尝试可能扑空，
	// 改成轮询重试直到找到窗口为止（最多 ~8 秒）
	go func() {
		for i := 0; i < 40; i++ {
			if setTopmost("ALERT_FULLSCREEN") {
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
	}()
	// 兜底：前端 5 秒内没发就绪信号（渲染异常/桥失败）也强制起播，宁可白板有声
	if c.params != nil {
		go func() {
			time.Sleep(5 * time.Second)
			c.startAudio.Do(func() { initAlertAudio(c.params) })
		}()
	}
}

// Ready 前端内容渲染完成后回调：铃声与画面同步出现，避免"白板期先响铃"
func (c *AlertController) Ready() {
	if c.params != nil {
		// 先置顶再改标题：标题一变成 ALERT_READY，按旧标题就再也找不到了。
		// 前端渲染快时 Ready 先于 onStartup 里的轮询执行，这里必须补一次置顶
		setTopmost("ALERT_FULLSCREEN")
		// 改窗口标题作为"内容就绪"外部可测信号（无边框窗口标题不显示，无 UI 影响）
		runtime.WindowSetTitle(c.ctx, "ALERT_READY")
		// 巩固置顶：弹框出现后的前几秒内重复置顶，防止被其它 topmost 窗口
		// 或用户瞬时点击抢走前台（对新标题 ALERT_READY 轮询）
		go func() {
			for i := 0; i < 6; i++ {
				setTopmost("ALERT_READY")
				time.Sleep(500 * time.Millisecond)
			}
		}()
		go c.startAudio.Do(func() { initAlertAudio(c.params) })
	}
}

func (c *AlertController) Info() map[string]string {
	snoozeMin := c.params.SnoozeMin
	if snoozeMin <= 0 {
		snoozeMin = 5
	}
	// 剩余可用贪睡次数：-1=不限；0=已用完/禁用
	snoozeLeft := -1
	if c.params.NoSnooze {
		snoozeLeft = 0
	} else if c.params.SnoozeMax > 0 {
		snoozeLeft = c.params.SnoozeMax - c.params.SnoozeCount
		if snoozeLeft < 0 {
			snoozeLeft = 0
		}
	}
	return map[string]string{
		"id":    c.params.ID,
		"title": c.params.Title,
		"note":  c.params.Note,
		"theme": c.params.Theme,
		"bg":    bgKind(c.params.BgPath), // image / video / 空=无自定义背景
		"accent": c.params.Accent,
		"snoozeMin":  fmt.Sprintf("%d", snoozeMin),
		"snoozeLeft": fmt.Sprintf("%d", snoozeLeft),
	}
}

// Quit 停止音乐并退出弹框
func (c *AlertController) Quit() {
	stopAlertMusic()
	runtime.Quit(c.ctx)
	// runtime.Quit 在独立弹框进程（Frameless+Fullscreen）偶发退不干净，
	// 表现为「我知道了」要点两次才关。800ms 后强杀兜底（挂件同款修法）
	go func() {
		time.Sleep(800 * time.Millisecond)
		os.Exit(0)
	}()
}

// Snooze 贪睡：写请求文件（主进程在弹框进程退出后读取重排）再关窗。
// 写文件必须在 Quit 之前完成（退出后进程就没了）。
func (c *AlertController) Snooze() {
	if c.params != nil && c.params.ID != "" {
		min := c.params.SnoozeMin
		if min <= 0 {
			min = 5
		}
		req := map[string]interface{}{
			"until": time.Now().Add(time.Duration(min) * time.Minute).Format(time.RFC3339),
			"count": c.params.SnoozeCount + 1,
		}
		if b, err := json.Marshal(req); err == nil {
			_ = os.WriteFile(snoozeFilePath(c.params.ID), b, 0644)
		}
	}
	stopAlertMusic()
	runtime.Quit(c.ctx)
	// 同 Quit：强杀兜底防退不干净（snooze 文件在 Quit 前已写好，强杀无副作用）
	go func() {
		time.Sleep(800 * time.Millisecond)
		os.Exit(0)
	}()
}

func startAlertWindow(p *alertParams) {
	ctl := &AlertController{params: p}
	// 铃声不在窗口前起播：等前端 Ready()（或 5 秒兜底），避免白板期先出声
	// 启动闪现色跟随主题（webview 绘制前的第一帧）
	bg := map[string][3]uint8{
		"light":     {0xF2, 0xF2, 0xF7},
		"dark":      {0x0F, 0x0F, 0x10},
		"vermilion": {0xFA, 0xF3, 0xEF},
		"mint":      {0xF0, 0xF7, 0xF3},
	}[p.Theme]
	if bg == ([3]uint8{}) {
		bg = [3]uint8{0xF2, 0xF2, 0xF7}
	}
	err := wails.Run(&options.App{
		Title:            "ALERT_FULLSCREEN",
		Width:            1280,
		Height:           800,
		Frameless:        true,
		WindowStartState: options.Fullscreen,
		AssetServer:      &assetserver.Options{Assets: assets, Handler: alertBgHandler(p)},
		BackgroundColour: &options.RGBA{R: bg[0], G: bg[1], B: bg[2], A: 255},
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

// alertBgMIME 按扩展名返回背景文件的 Content-Type；不支持的类型返回空。
// 覆盖 WebView2(Chromium) 能解码的全部图片格式 + mp4/webm 视频
func alertBgMIME(ext string) string {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg", ".jfif", ".pjpeg", ".pjp":
		return "image/jpeg"
	case ".png", ".apng":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".bmp":
		return "image/bmp"
	case ".avif":
		return "image/avif"
	case ".svg":
		return "image/svg+xml"
	case ".ico":
		return "image/x-icon"
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	}
	return ""
}

// bgKind 背景文件种类：image / video / 空（路径为空或类型不支持）
func bgKind(path string) string {
	if path == "" {
		return ""
	}
	switch mt := alertBgMIME(filepath.Ext(path)); {
	case strings.HasPrefix(mt, "image/"):
		return "image"
	case strings.HasPrefix(mt, "video/"):
		return "video"
	}
	return ""
}

// alertBgHandler 弹框背景文件服务：/alertbg 只输出当前配置的那一个文件。
// 不接受任何路径参数，主窗口前端也不挂这个路由，不构成任意文件读取
func alertBgHandler(p *alertParams) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/alertbg" || p == nil || p.BgPath == "" {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(p.BgPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		if mt := alertBgMIME(filepath.Ext(p.BgPath)); mt != "" {
			w.Header().Set("Content-Type", mt)
		}
		_, _ = io.Copy(w, f)
	})
}
