package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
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

	// 睡眠唤醒守护：计划变化时 pokeWake 重算
	wakeReset chan struct{}

	// 快速倒计时（落盘到 countdowns.json，重启后恢复剩余时间）
	cdMu           sync.Mutex
	cdItems        map[string]*cdItem
	cdWidgetCmd    *exec.Cmd // 桌面挂件子进程（最小化时展示）
	cdWidgetClosed bool      // 用户手动关过挂件：本次会话内不再自动弹
	trayCdStatus   *systray.MenuItem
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
	return &App{alerting: map[string]bool{}, cdItems: map[string]*cdItem{}, wakeReset: make(chan struct{}, 1)}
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
	go a.startWakeLoop()
	a.pokeWake() // 初始唤醒定时器
	a.restoreCountdowns()
	go loadExtraHolidays() // 加载联网更新的假期数据
	go refreshHolidays()   // 后台拉取未内置年份的官方假期数据（失败静默）
	go a.autoBackup()      // 每天第一次启动静默备份一份
	go a.startHotkeys()    // 全局热键（Ctrl+Alt+D 快速倒计时）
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
		a.trayCdStatus = systray.AddMenuItem("⏳ 无进行中的倒计时", "")
		a.trayCdStatus.Disable()
		systray.AddSeparator()
		systray.AddMenuItem("显示主界面", "").Click(func() {
			runtime.WindowUnminimise(a.ctx)
			runtime.WindowShow(a.ctx)
		})
		// 快捷倒计时：不用切回主界面，右键托盘直接开
		systray.AddSeparator()
		systray.AddMenuItem("⏳ 快速倒计时 5 分钟", "").Click(func() { a.StartCountdown(300, "") })
		systray.AddMenuItem("⏳ 快速倒计时 25 分钟", "").Click(func() { a.StartCountdown(1500, "") })
		systray.AddMenuItem("⏳ 快速倒计时 45 分钟", "").Click(func() { a.StartCountdown(2700, "") })
		systray.AddMenuItem("退出", "").Click(func() {
			systray.Quit()
			runtime.Quit(a.ctx)
		})
		go a.trayCdStatusLoop()
	}, func() {})
}

// trayCdStatusLoop 托盘菜单动态显示倒计时状态（每 15 秒刷新）
func (a *App) trayCdStatusLoop() {
	for {
		time.Sleep(15 * time.Second)
		if a.trayCdStatus == nil || a.store == nil {
			continue
		}
		items := a.ListCountdowns()
		if len(items) == 0 {
			a.trayCdStatus.SetTitle("⏳ 无进行中的倒计时")
		} else {
			rem := items[0].End - time.Now().Unix()
			if rem < 0 {
				rem = 0
			}
			a.trayCdStatus.SetTitle(fmt.Sprintf("⏳ 最近还剩 %02d:%02d:%02d（共 %d 个）", rem/3600, rem%3600/60, rem%60, len(items)))
		}
	}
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
	a.pokeWake()
	return saved
}

func (a *App) SetAlarmsEnabled(ids []string, enabled bool) {
	a.store.SetEnabled(ids, enabled)
	a.pokeWake()
}

func (a *App) DeleteAlarms(ids []string) {
	a.store.Delete(ids)
	a.pokeWake()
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
	if s.AutoStopMin == 0 {
		s.AutoStopMin = 3 // 前端传 0 一律按默认 3 分钟处理（-1 才是不限）
	}
	out := a.store.SaveSettings(s)
	a.pokeWake()
	return out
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

// GetHistory 触发历史（响铃/补响/假日跳过/贪睡/倒计时），最新在前
func (a *App) GetHistory(limit int) []HistEntry {
	return a.store.GetHistory(limit)
}

// ClearHistory 清空触发历史
func (a *App) ClearHistory() {
	a.store.mu.Lock()
	a.store.history = nil
	a.store.saveHistoryLocked()
	a.store.mu.Unlock()
}

// DetectWakeSupport 检测系统是否允许唤醒计时器（睡眠唤醒功能依赖它），返回结论文案
func (a *App) DetectWakeSupport() string {
	out, err := exec.Command("powercfg", "/q", "SCHEME_CURRENT", "SUB_SLEEP", "RTCWAKE").CombinedOutput()
	if err != nil {
		return "无法读取电源设置（powercfg 不可用），请在控制面板确认「允许唤醒计时器」已开启"
	}
	s := string(out)
	ac := strings.Contains(s, "交流电源设置索引: 0x00000001")
	dc := strings.Contains(s, "直流电源设置索引: 0x00000001")
	switch {
	case ac && dc:
		return "✅ 接通电源和电池供电时都允许唤醒计时器，睡眠唤醒功能可正常工作"
	case ac:
		return "⚠️ 仅接通电源时允许唤醒计时器；电池供电时可能无法唤醒，建议在电源选项中开启"
	case dc:
		return "⚠️ 仅电池供电时允许唤醒计时器；接通电源时可能无法唤醒，建议在电源选项中开启"
	default:
		return "❌ 系统当前禁用了唤醒计时器。请在控制面板 → 电源选项 → 更改高级电源设置 → 睡眠 → 允许唤醒计时器，设为「启用」后睡眠唤醒才能生效"
	}
}

// ---------- 弹框进程 ----------

// SpawnAlert 启动独立的全屏提醒进程
func (a *App) SpawnAlert(alarm Alarm) {
	a.spawnAlert(alarm, 0)
}

// spawnAlert 弹框进程；snoozeCount 为已贪睡次数（贪睡重排时传入，用于上限判断）
func (a *App) spawnAlert(alarm Alarm, snoozeCount int) {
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
		snoozeMin := st.SnoozeMin
		if snoozeMin <= 0 {
			snoozeMin = 5
		}
		cmd := exec.Command(exe, "--alert",
			"--id="+alarm.ID,
			"--title="+alarm.Title,
			"--note="+alarm.Note,
			"--music="+music,
			"--volume="+volume,
			"--theme="+st.Theme,
			"--bg="+bg,
			"--accent="+st.AccentColor,
			"--autostop="+fmt.Sprintf("%d", st.AutoStopMin),
			"--snooze="+fmt.Sprintf("%d", snoozeMin),
			"--snoozemax="+fmt.Sprintf("%d", st.SnoozeMax),
			"--snoozecount="+fmt.Sprintf("%d", snoozeCount))
		// 无贪睡：全局开关开启，或倒数日提醒（ID 以 cntd- 开头，本就是一次性通知）→ 不显示「再睡」按钮
		if st.SnoozeOff || strings.HasPrefix(alarm.ID, "cntd-") {
			cmd.Args = append(cmd.Args, "--nosnooze")
		}
		cmd.Env = childWebviewEnv("alert") // 独立 WebView2 缓存，避免与主进程锁冲突
		if err := cmd.Start(); err != nil {
			runtime.LogErrorf(a.ctx, "启动提醒窗口失败: %v", err)
			return
		}
		_ = cmd.Wait() // 等提醒窗口关闭再解锁该闹钟

		// 贪睡请求：弹框进程点「再睡 N 分钟」时会写 snooze-<id>.json 后退出
		if next, count, ok := a.consumeSnooze(alarm.ID); ok {
			a.store.AppendHistory("snooze", alarm.Title, "贪睡，稍后重响", time.Now())
			a.alertMu.Lock()
			delete(a.alerting, alarm.ID)
			a.alertMu.Unlock()
			time.Sleep(time.Until(next)) // 到点重新弹框（弹框参数不变，可继续贪睡）
			a.spawnAlert(alarm, count)
		}
	}()
}

// snoozeFilePath 贪睡请求文件（弹框进程写，主进程读后删除）
func snoozeFilePath(id string) string {
	return filepath.Join(dataDir(), "snooze-"+id+".json")
}

// consumeSnooze 读取并清除贪睡请求文件；无请求返回 ok=false。
// count 为该文件里记录的累计贪睡次数（弹框写入的已是 +1 后的值）
func (a *App) consumeSnooze(id string) (time.Time, int, bool) {
	if id == "" {
		return time.Time{}, 0, false
	}
	path := snoozeFilePath(id)
	b, err := os.ReadFile(path)
	if err != nil {
		return time.Time{}, 0, false
	}
	_ = os.Remove(path)
	var req struct {
		Until string `json:"until"`
		Count int    `json:"count"`
	}
	if json.Unmarshal(b, &req) != nil || req.Until == "" {
		return time.Time{}, 0, false
	}
	t, err := time.ParseInLocation(time.RFC3339, req.Until, time.Local)
	if err != nil {
		return time.Time{}, 0, false
	}
	return t, req.Count, true
}

// ---------- 快速倒计时（支持多个并行） ----------

// cdItem 单个进行中的倒计时（落盘到 countdowns.json，重启后恢复）
type cdItem struct {
	ID    string
	Title string
	End   time.Time
	Total int64
	Timer *time.Timer
}

// CdItemView 前端视图：End 用 Unix 秒，前端本地自算剩余时间（零漂移）
type CdItemView struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	End   int64  `json:"end"`
	Total int64  `json:"total"`
}

// cdFile 倒计时持久化文件
func cdFile() string { return filepath.Join(dataDir(), "countdowns.json") }

// saveCdLocked 把进行中的倒计时写盘（须持有 cdMu）
func (a *App) saveCdLocked() {
	b, err := json.Marshal(a.listCdLocked())
	if err != nil {
		return
	}
	tmp := cdFile() + ".tmp"
	if os.WriteFile(tmp, b, 0644) == nil {
		_ = os.Rename(tmp, cdFile())
	}
}

// restoreCountdowns 启动时恢复上次进行中的倒计时（已到期的静默丢弃，不补响）
func (a *App) restoreCountdowns() {
	b, err := os.ReadFile(cdFile())
	if err != nil {
		return
	}
	var items []CdItemView
	if json.Unmarshal(b, &items) != nil {
		return
	}
	now := time.Now().Unix()
	restored := 0
	for _, it := range items {
		if it.End <= now {
			continue
		}
		n := &cdItem{ID: it.ID, Title: it.Title, End: time.Unix(it.End, 0), Total: it.Total}
		n.Timer = time.AfterFunc(time.Duration(it.End-now)*time.Second, func() {
			a.finishCountdown(it.ID)
		})
		a.cdMu.Lock()
		a.cdItems[it.ID] = n
		a.cdMu.Unlock()
		restored++
	}
	if restored > 0 && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "countdown:restored")
	}
}

// StartCountdown 启动一个新的倒计时（多个并行互不影响），返回其 ID
func (a *App) StartCountdown(seconds int, title string) string {
	if seconds <= 0 {
		return ""
	}
	id := fmt.Sprintf("cd-%d-%s", time.Now().UnixNano(), randSuffix())
	it := &cdItem{
		ID:    id,
		Title: title,
		End:   time.Now().Add(time.Duration(seconds) * time.Second),
		Total: int64(seconds),
	}
	it.Timer = time.AfterFunc(time.Duration(seconds)*time.Second, func() {
		a.finishCountdown(id)
	})
	a.cdMu.Lock()
	a.cdItems[id] = it
	// 倒计时集合变了：挂件内容作废，杀掉等前端按需重弹；解锁自动弹出
	a.killCdWidgetLocked()
	a.cdWidgetClosed = false
	a.saveCdLocked()
	a.cdMu.Unlock()
	return id
}

// finishCountdown 倒计时到点：弹框提醒并移除条目
func (a *App) finishCountdown(id string) {
	a.cdMu.Lock()
	it, ok := a.cdItems[id]
	if ok && time.Now().Before(it.End) {
		// 已被取消/替换后的残留定时器，不触发
		a.cdMu.Unlock()
		return
	}
	var title string
	if ok {
		title = it.Title
		delete(a.cdItems, id)
	}
	empty := len(a.cdItems) == 0
	a.saveCdLocked()
	a.cdMu.Unlock()
	if !ok {
		return
	}
	a.store.AppendHistory("countdown", defaultIfEmpty(title, "倒计时"), "倒计时结束", time.Now())
	a.SpawnAlert(Alarm{
		ID:    "cd-" + time.Now().Format("20060102150405"),
		Title: defaultIfEmpty(title, "倒计时结束"),
		Note:  "你设定的倒计时到了。",
	})
	if empty {
		a.hideCdWidget() // 最后一个倒计时结束，挂件退场
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "countdown:done")
	}
}

// CancelCountdown 取消指定倒计时；id 为空则取消全部
func (a *App) CancelCountdown(id string) {
	a.cdMu.Lock()
	defer a.cdMu.Unlock()
	for key, it := range a.cdItems {
		if id == "" || key == id {
			if it.Timer != nil {
				it.Timer.Stop()
			}
			delete(a.cdItems, key)
		}
	}
	a.killCdWidgetLocked()
	a.cdWidgetClosed = false
	a.saveCdLocked()
}

// processCdCmds 处理子进程（挂件/弹框）通过命令文件发来的倒计时请求。
// 命令文件在 dataDir/cdcmd/ 下，每秒被 scheduler tick 调一次，处理完即删
func (a *App) processCdCmds() {
	dir := cdCmdDir()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		return
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		p := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		_ = os.Remove(p)
		var cmd struct {
			Op      string `json:"op"` // cancel=取消倒计时 snooze=再来N分钟
			ID      string `json:"id"`
			Minutes int    `json:"minutes"`
			Title   string `json:"title"`
		}
		if json.Unmarshal(b, &cmd) != nil {
			continue
		}
		switch cmd.Op {
		case "cancel":
			a.CancelCountdown(cmd.ID)
		case "snooze":
			if cmd.Minutes <= 0 {
				cmd.Minutes = 5
			}
			a.StartCountdown(cmd.Minutes*60, cmd.Title)
		}
	}
}

// cdCmdDir 子进程 → 主进程的倒计时命令目录
func cdCmdDir() string { return filepath.Join(dataDir(), "cdcmd") }

// WriteCdCmd 供子进程（挂件）写命令文件用的包级入口
func writeCdCmd(op, id string, minutes int, title string) {
	dir := cdCmdDir()
	if os.MkdirAll(dir, 0755) != nil {
		return
	}
	req := map[string]interface{}{"op": op, "id": id, "minutes": minutes, "title": title}
	if b, err := json.Marshal(req); err == nil {
		name := fmt.Sprintf("%d-%s.json", time.Now().UnixNano(), randSuffix())
		_ = os.WriteFile(filepath.Join(dir, name), b, 0644)
	}
}

// ListCountdowns 当前所有进行中的倒计时（按结束时间升序）
func (a *App) ListCountdowns() []CdItemView {
	a.cdMu.Lock()
	defer a.cdMu.Unlock()
	return a.listCdLocked()
}

func (a *App) listCdLocked() []CdItemView {
	out := make([]CdItemView, 0, len(a.cdItems))
	for _, it := range a.cdItems {
		out = append(out, CdItemView{ID: it.ID, Title: it.Title, End: it.End.Unix(), Total: it.Total})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].End < out[j].End })
	return out
}

// ShowCdWidget 拉起/刷新桌面挂件子进程（主窗口最小化时由前端调用）。
// 强制重弹：以最新倒计时集合为准；用户手动关过或无倒计时时不弹
func (a *App) ShowCdWidget() {
	a.cdMu.Lock()
	defer a.cdMu.Unlock()
	if len(a.cdItems) == 0 || a.cdWidgetClosed {
		return
	}
	items, err := json.Marshal(a.listCdLocked())
	if err != nil {
		return
	}
	a.killCdWidgetLocked()
	exe, err := os.Executable()
	if err != nil {
		return
	}
	args := []string{"--cdwidget", "--items=" + string(items)}
	if accent := a.store.GetSettings().AccentColor; accent != "" {
		args = append(args, "--accent="+accent)
	}
	cmd := exec.Command(exe, args...)
	cmd.Env = childWebviewEnv("cdwidget") // 独立 WebView2 缓存，避免与主进程锁冲突
	if err := cmd.Start(); err != nil {
		return
	}
	a.cdWidgetCmd = cmd
	go func(cmd *exec.Cmd) {
		_ = cmd.Wait()
		a.cdMu.Lock()
		// 只有仍登记为当前挂件才算"用户手动关"（被主动杀掉刷新的不算）
		if a.cdWidgetCmd == cmd {
			a.cdWidgetCmd = nil
			a.cdWidgetClosed = true
		}
		a.cdMu.Unlock()
	}(cmd)
}

// HideCdWidget 关闭桌面挂件子进程（若有）；供前端在窗口恢复前台/倒计时结束时调用
func (a *App) HideCdWidget() { a.hideCdWidget() }

// hideCdWidget 内部实现：需自行加锁
func (a *App) hideCdWidget() {
	a.cdMu.Lock()
	defer a.cdMu.Unlock()
	a.killCdWidgetLocked()
}

// killCdWidgetLocked 杀掉当前挂件进程（须持有 cdMu）
func (a *App) killCdWidgetLocked() {
	cmd := a.cdWidgetCmd
	a.cdWidgetCmd = nil
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}
