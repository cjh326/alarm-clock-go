package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Alarm 闹钟数据模型
type Alarm struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Note      string `json:"note"`
	Enabled   bool   `json:"enabled"`
	Repeat    string `json:"repeat"` // once=一次性 daily=每天 workday=工作日(智能节假日) weekly=每周几
	Date      string `json:"date,omitempty"`
	Time      string `json:"time"`
	Weekdays  []int  `json:"weekdays,omitempty"`
	LastFired string `json:"lastFired,omitempty"`
	MusicPath string `json:"musicPath,omitempty"` // 独立铃声；空=跟随全局设置
	Tag       string `json:"tag,omitempty"`       // 分组标签（如 工作/生活）；空=无标签
}

// Settings 应用设置
type Settings struct {
	Theme       string  `json:"theme"`       // light / dark / vermilion / mint
	MusicPath   string  `json:"musicPath"`
	Volume      float64 `json:"volume"`
	AlertBg     string  `json:"alertBg"`      // 弹框背景文件（图片或视频）路径；空=跟随主题
	AccentColor string  `json:"accentColor"`  // 自定义主题色（#RRGGBB）；空=跟随皮肤默认
	WakeEnabled bool    `json:"wakeEnabled"`  // 睡眠唤醒+补响（默认关，设置页勾选开启）
	AutoStopMin int     `json:"autoStopMin"`  // 响铃自动停分钟数；-1=不限；0 视为默认 3
	CdWidgetOn       bool    `json:"cdWidgetOn"`       // 最小化时桌面居中显示倒计时挂件（默认开）
	CdWidgetAlwaysOn bool    `json:"cdWidgetAlwaysOn"` // 倒计时进行中挂件常驻桌面（主界面在前台也显示；默认关）
	SnoozeMin        int     `json:"snoozeMin"`        // 贪睡间隔分钟（默认 5）
	SnoozeMax        int     `json:"snoozeMax"`        // 贪睡次数上限；0=不限
	SnoozeOff        bool    `json:"snoozeOff"`        // 无贪睡模式：所有弹框不显示「再睡」按钮（倒数日提醒本就强制无贪睡）
}

// Store JSON 文件存储（线程安全）
type Store struct {
	mu       sync.Mutex
	dir      string
	alarms   []Alarm
	settings Settings
	notes    []Note // 备忘录
	history  []HistEntry
	countdays []Countday // 倒数日
}

// HistEntry 触发历史记录（闹钟响铃/补响/假日跳过/贪睡/倒计时结束）
type HistEntry struct {
	Time  string `json:"time"`           // 2006-01-02 15:04
	Kind  string `json:"kind"`           // fired=响铃 catchup=补响 skipped=假日跳过 snooze=贪睡 countdown=倒计时
	Title string `json:"title"`
	Note  string `json:"note,omitempty"` // 补充说明
}

func dataDir() string {
	// 数据统一放用户配置目录：exe 复制到哪都干干净净，不留 data 文件夹
	if cfg, err := os.UserConfigDir(); err == nil {
		d := filepath.Join(cfg, "定时闹钟GO", "data")
		migrateLegacyData(d)
		return d
	}
	// 兜底：拿不到配置目录时才退回 exe 旁边
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "data")
	}
	return "data"
}

// migrateLegacyData 旧版数据存在 exe 旁的 data/ 里，首次运行自动拷贝到新目录（只拷不删，旧的保留）
func migrateLegacyData(newDir string) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	oldDir := filepath.Join(filepath.Dir(exe), "data")
	if oldDir == newDir {
		return
	}
	os.MkdirAll(newDir, 0755)
	for _, f := range []string{"alarms.json", "settings.json"} {
		dst := filepath.Join(newDir, f)
		if _, err := os.Stat(dst); err == nil {
			continue // 新目录已有，不覆盖
		}
		if b, err := os.ReadFile(filepath.Join(oldDir, f)); err == nil {
			_ = os.WriteFile(dst, b, 0644)
		}
	}
}

func NewStore() (*Store, error) {
	dir := dataDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	s := &Store{dir: dir, settings: Settings{Volume: 0.8, CdWidgetOn: true}}
	s.loadAlarms()
	s.loadSettings()
	s.loadNotes()
	s.loadHistory()
	s.loadCountdays()
	return s, nil
}

func (s *Store) alarmsFile() string { return filepath.Join(s.dir, "alarms.json") }
func (s *Store) settingsFile() string { return filepath.Join(s.dir, "settings.json") }

func (s *Store) loadAlarms() {
	b, err := os.ReadFile(s.alarmsFile())
	if err != nil {
		return
	}
	_ = json.Unmarshal(b, &s.alarms)
}

func (s *Store) loadSettings() {
	b, err := os.ReadFile(s.settingsFile())
	if err != nil {
		// 首次运行默认值
		s.settings.AutoStopMin = 3
		return
	}
	_ = json.Unmarshal(b, &s.settings)
	if s.settings.AutoStopMin == 0 { // 未设置过 → 默认 3 分钟自动停
		s.settings.AutoStopMin = 3
	}
}

func (s *Store) saveAlarmsLocked() {
	b, _ := json.MarshalIndent(s.alarms, "", "  ")
	tmp := s.alarmsFile() + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err == nil {
		_ = os.Rename(tmp, s.alarmsFile())
	}
}

func (s *Store) saveSettingsLocked() {
	b, _ := json.MarshalIndent(s.settings, "", "  ")
	tmp := s.settingsFile() + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err == nil {
		_ = os.Rename(tmp, s.settingsFile())
	}
}

func (s *Store) List() []Alarm {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Alarm, len(s.alarms))
	copy(out, s.alarms)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Time != out[j].Time {
			return out[i].Time < out[j].Time
		}
		return out[i].Title < out[j].Title
	})
	return out
}

func (s *Store) Save(a Alarm) Alarm {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a.ID == "" {
		a.ID = newID()
	}
	for i := range s.alarms {
		if s.alarms[i].ID == a.ID {
			s.alarms[i] = a
			s.saveAlarmsLocked()
			return a
		}
	}
	s.alarms = append(s.alarms, a)
	s.saveAlarmsLocked()
	return a
}

func (s *Store) SetEnabled(ids []string, enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	for i := range s.alarms {
		for _, id := range ids {
			if s.alarms[i].ID == id {
				s.alarms[i].Enabled = enabled
				changed = true
			}
		}
	}
	if changed {
		s.saveAlarmsLocked()
	}
}

func (s *Store) Delete(ids []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	del := map[string]bool{}
	for _, id := range ids {
		del[id] = true
	}
	out := s.alarms[:0]
	for _, a := range s.alarms {
		if !del[a.ID] {
			out = append(out, a)
		}
	}
	s.alarms = out
	s.saveAlarmsLocked()
}

// MarkFired 记录触发时间，防止同一分钟内重复触发
func (s *Store) MarkFired(id string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.alarms {
		if s.alarms[i].ID == id {
			s.alarms[i].LastFired = now.Format("2006-01-02 15:04")
		}
	}
	s.saveAlarmsLocked()
}

func (s *Store) GetSettings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings
}

func (s *Store) SaveSettings(st Settings) Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st.Volume < 0 || st.Volume > 1 {
		st.Volume = 0.8
	}
	s.settings = st
	s.saveSettingsLocked()
	return s.settings
}

func newID() string {
	// 简单可读 ID：时间戳 + 随机后缀，桌面单机够用
	return "a" + time.Now().Format("20060102150405") + randSuffix()
}

// ---------- 触发历史 ----------

func (s *Store) historyFile() string { return filepath.Join(s.dir, "history.json") }

func (s *Store) loadHistory() {
	b, err := os.ReadFile(s.historyFile())
	if err != nil {
		return
	}
	_ = json.Unmarshal(b, &s.history)
}

func (s *Store) saveHistoryLocked() {
	b, _ := json.Marshal(s.history)
	tmp := s.historyFile() + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err == nil {
		_ = os.Rename(tmp, s.historyFile())
	}
}

// AppendHistory 追加一条触发历史；同 Kind+Title+Time（精确到分钟）重复则跳过。最多保留 500 条
func (s *Store) AppendHistory(kind, title, note string, t time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := HistEntry{Time: t.Format("2006-01-02 15:04"), Kind: kind, Title: title, Note: note}
	for _, h := range s.history {
		if h.Kind == e.Kind && h.Title == e.Title && h.Time == e.Time {
			return
		}
	}
	s.history = append(s.history, e)
	if len(s.history) > 500 {
		s.history = s.history[len(s.history)-500:]
	}
	s.saveHistoryLocked()
}

// GetHistory 最近 limit 条历史（最新在前）；limit<=0 默认 200
func (s *Store) GetHistory(limit int) []HistEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	if limit <= 0 || limit > len(s.history) {
		limit = len(s.history)
	}
	out := make([]HistEntry, 0, limit)
	for i := len(s.history) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, s.history[i])
	}
	return out
}
