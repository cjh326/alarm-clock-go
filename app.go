package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/energye/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App 主窗口应用
type App struct {
	ctx       context.Context
	store     *Store
	scheduler *Scheduler
	alerting  map[string]bool // 正在弹框中的闹钟，防止重复弹
	alertMu   sync.Mutex
}

type BatchGenReq struct {
	Title       string   `json:"title"`
	Note        string   `json:"note"`
	Repeat      string   `json:"repeat"`   // once/daily/weekly
	StartDate   string   `json:"startDate"`
	EndDate     string   `json:"endDate"`
	TimeList    []string `json:"timeList"`
	RangeStart  string   `json:"rangeStart"`
	RangeEnd    string   `json:"rangeEnd"`
	IntervalMin int      `json:"intervalMin"`
	Weekdays    []int    `json:"weekdays"`
}

func NewApp() *App {
	return &App{alerting: map[string]bool{}}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	store, err := NewStore()
	if err != nil {
		runtime.LogErrorf(ctx, "初始化存储失败: %v", err)
	}
	a.store = store
	a.scheduler = NewScheduler(a.store, a)
	go a.scheduler.Run()
	go a.initTray()
}

// domReady 页面加载完毕、窗口已实际显示——此时最大化才真正生效
// （Wails 的 WindowStartState / runtime.WindowMaximise 在 Windows 无边框窗口上均不生效，
//  只能直接调 Win32 ShowWindow(SW_MAXIMIZE)）
// 启动初期 WebView2 的窗口状态变化会吞掉最大化指令，所以重试直到 IsZoomed 确认为止
func (a *App) domReady(ctx context.Context) {
	go func() {
		const title = "定时闹钟GO"
		for i := 0; i < 20; i++ { // 最多重试 20 次 × 500ms = 10 秒
			maximizeWindowByTitle(title)
			if isWindowZoomed(title) {
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()
}

// beforeClose 拦截窗口关闭 → 隐藏到托盘
func (a *App) beforeClose(ctx context.Context) bool {
	runtime.WindowHide(ctx)
	return true
}

// ---------- 托盘 ----------

func (a *App) initTray() {
	// 左键/双击托盘图标 = 直接弹出主窗口（不注册的话左键默认什么都不做）
	showMain := func(m systray.IMenu) {
		runtime.WindowUnminimise(a.ctx)
		runtime.WindowShow(a.ctx)
	}
	systray.SetOnClick(showMain)
	systray.SetOnDClick(showMain)
	systray.Run(func() {
		systray.SetIcon(appIconICO)
		systray.SetTooltip("定时闹钟GO")
		systray.AddMenuItem("定时闹钟运行中", "").Disable()
		systray.AddSeparator()
		systray.AddMenuItem("显示主界面", "").Click(func() {
			runtime.WindowUnminimise(a.ctx)
			runtime.WindowShow(a.ctx)
		})
		systray.AddMenuItem("退出", "").Click(func() {
			systray.Quit()
			runtime.Quit(a.ctx)
		})
	}, func() {})
}

// ---------- 前端绑定方法 ----------

func (a *App) GetAlarms() []Alarm {
	return a.store.List()
}

func (a *App) SaveAlarm(alarm Alarm) Alarm {
	alarm.Title = defaultIfEmpty(alarm.Title, "闹钟")
	alarm.Repeat = defaultIfEmpty(alarm.Repeat, "once")
	if alarm.Repeat == "once" && alarm.Date == "" {
		alarm.Date = time.Now().Format("2006-01-02")
	}
	saved := a.store.Save(alarm)
	return saved
}

func (a *App) SetAlarmsEnabled(ids []string, enabled bool) {
	a.store.SetEnabled(ids, enabled)
}

func (a *App) DeleteAlarms(ids []string) {
	a.store.Delete(ids)
}

// BatchGenerate 批量生成闹钟
func (a *App) BatchGenerate(req BatchGenReq) ([]Alarm, error) {
	times := []string{}
	if len(req.TimeList) > 0 {
		times = append(times, req.TimeList...)
	} else if req.RangeStart != "" && req.RangeEnd != "" && req.IntervalMin > 0 {
		times = genTimeRange(req.RangeStart, req.RangeEnd, req.IntervalMin)
	}
	if len(times) == 0 {
		return nil, fmt.Errorf("请填写时间列表或时间范围")
	}
	dates := []string{}
	switch req.Repeat {
	case "once":
		if req.StartDate == "" {
			return nil, fmt.Errorf("请选择日期")
		}
		start, err := time.ParseInLocation("2006-01-02", req.StartDate, time.Local)
		if err != nil {
			return nil, fmt.Errorf("日期格式错误")
		}
		end := start
		if req.EndDate != "" {
			e, err := time.ParseInLocation("2006-01-02", req.EndDate, time.Local)
			if err != nil {
				return nil, fmt.Errorf("结束日期格式错误")
			}
			end = e
		}
		for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
			dates = append(dates, d.Format("2006-01-02"))
		}
	default:
		dates = []string{""} // 非一次性不写日期
	}

	title := defaultIfEmpty(req.Title, "闹钟")
	created := []Alarm{}
	for _, date := range dates {
		for _, t := range times {
			a2 := Alarm{
				ID:       "",
				Title:    expandTitle(title, date, t),
				Note:     req.Note,
				Enabled:  true,
				Repeat:   req.Repeat,
				Date:     date,
				Time:     t,
				Weekdays: req.Weekdays,
			}
			created = append(created, a.store.Save(a2))
		}
	}
	return created, nil
}

func genTimeRange(start, end string, interval int) []string {
	sh, sm := parseTime(start)
	eh, em := parseTime(end)
	if sh < 0 || eh < 0 || interval <= 0 {
		return nil
	}
	out := []string{}
	for t := sh*60 + sm; t <= eh*60+em; t += interval {
		out = append(out, fmt.Sprintf("%02d:%02d", t/60, t%60))
	}
	return out
}

// expandTitle 支持占位符 {time} {date}
func expandTitle(title, date, t string) string {
	r := strings.NewReplacer("{time}", t, "{date}", date)
	return r.Replace(title)
}

func defaultIfEmpty(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return strings.TrimSpace(s)
}

func (a *App) GetSettings() Settings {
	return a.store.GetSettings()
}

func (a *App) SaveSettings(s Settings) Settings {
	return a.store.SaveSettings(s)
}

// ChooseMusic 弹出文件选择框挑选自定义音乐
func (a *App) ChooseMusic() string {
	if a.ctx == nil {
		return ""
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "选择提醒音乐",
		Filters: []runtime.FileFilter{{DisplayName: "音频文件 (*.mp3;*.wav)", Pattern: "*.mp3;*.wav"}},
	})
	if err != nil || path == "" {
		return ""
	}
	return path
}

// ChooseAlertBg 弹出文件选择框挑选弹框背景（图片或视频）
func (a *App) ChooseAlertBg() string {
	if a.ctx == nil {
		return ""
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择弹框背景",
		Filters: []runtime.FileFilter{{
			DisplayName: "图片和视频 (*.jpg;*.jpeg;*.jfif;*.pjpeg;*.pjp;*.png;*.apng;*.webp;*.gif;*.bmp;*.avif;*.svg;*.ico;*.mp4;*.webm)",
			Pattern:     "*.jpg;*.jpeg;*.jfif;*.pjpeg;*.pjp;*.png;*.apng;*.webp;*.gif;*.bmp;*.avif;*.svg;*.ico;*.mp4;*.webm",
		}},
	})
	if err != nil || path == "" {
		return ""
	}
	return path
}

// PreviewMusic 试听铃声（path 为空则播放内置默认音），循环播放直到 StopPreview
func (a *App) PreviewMusic(path string) {
	st := a.store.GetSettings()
	_ = startPreviewMusic(path, st.Volume)
}

// StopPreview 停止试听（speaker.Clear 瞬间静音，不会阻塞）
func (a *App) StopPreview() {
	stopPreviewMusic()
}

// TestAlert 立即弹一个测试提醒
func (a *App) TestAlert() {
	a.SpawnAlert(Alarm{ID: "test-" + time.Now().Format("150405.000000000"), Title: "测试提醒", Note: "这是一条测试提醒，点击关闭即可。"})
}

// GetAutoStart 查询开机启动状态
func (a *App) GetAutoStart() bool {
	return isAutoStart()
}

// SetAutoStart 设置/取消开机启动
func (a *App) SetAutoStart(enable bool) error {
	return setAutoStart(enable)
}

// QuitApp 真正退出程序（右上角叉只是最小化到托盘）
func (a *App) QuitApp() {
	runtime.Quit(a.ctx)
}

// ---------- 弹框进程 ----------

// SpawnAlert 启动独立的全屏提醒进程
func (a *App) SpawnAlert(alarm Alarm) {
	a.alertMu.Lock()
	if a.alerting[alarm.ID] {
		a.alertMu.Unlock()
		return
	}
	a.alerting[alarm.ID] = true
	a.alertMu.Unlock()

	go func() {
		defer func() {
			a.alertMu.Lock()
			delete(a.alerting, alarm.ID)
			a.alertMu.Unlock()
		}()
		exe, err := os.Executable()
		if err != nil {
			return
		}
		st := a.store.GetSettings()
		volume := fmt.Sprintf("%.2f", st.Volume)
		// 铃声优先级：闹钟独立铃声 > 全局设置 > 内置默认音（builtin: 协议值直接透传）
		music := st.MusicPath
		if alarm.MusicPath != "" {
			if strings.HasPrefix(alarm.MusicPath, "builtin:") {
				music = alarm.MusicPath
			} else if _, err := os.Stat(alarm.MusicPath); err == nil {
				music = alarm.MusicPath
			}
		}
		if !strings.HasPrefix(music, "builtin:") {
			if _, err := os.Stat(music); err != nil {
				music = "" // 文件不存在则用内置默认音
			}
		}
		// 弹框背景：文件不存在则回退主题默认（跟铃声同一策略，图被删也不白屏）
		bg := st.AlertBg
		if bg != "" {
			if _, err := os.Stat(bg); err != nil {
				bg = ""
			}
		}
		cmd := exec.Command(exe, "--alert",
			"--id="+alarm.ID,
			"--title="+alarm.Title,
			"--note="+alarm.Note,
			"--music="+music,
			"--volume="+volume,
			"--theme="+st.Theme,
			"--bg="+bg,
			"--accent="+st.AccentColor)
		if err := cmd.Start(); err != nil {
			runtime.LogErrorf(a.ctx, "启动提醒窗口失败: %v", err)
			return
		}
		_ = cmd.Wait() // 等提醒窗口关闭再解锁该闹钟
	}()
}
