package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// loadJSONFile 从文件读取 JSON 到 v；文件不存在/解析失败静默返回
func loadJSONFile(path string, v interface{}) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	_ = json.Unmarshal(b, v)
}

// writeJSONFileAtomic 原子写 JSON 文件（临时文件 + 改名，避免写一半崩溃损坏数据）
func writeJSONFileAtomic(path string, v interface{}) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err == nil {
		_ = os.Rename(tmp, path)
	}
}

func randSuffix() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func parseFloatSafe(s string, def float64) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return v
}

// parseTime 解析 "HH:MM"
func parseTime(t string) (int, int) {
	if len(t) < 5 {
		return -1, -1
	}
	h := int(t[0]-'0')*10 + int(t[1]-'0')
	m := int(t[3]-'0')*10 + int(t[4]-'0')
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return -1, -1
	}
	return h, m
}

// matchAlarm 判断某闹钟在给定时刻是否应该触发
func matchAlarm(a Alarm, now time.Time) bool {
	h, m := parseTime(a.Time)
	if h < 0 {
		return false
	}
	if now.Hour() != h || now.Minute() != m {
		return false
	}
	switch a.Repeat {
	case "once":
		return a.Date == now.Format("2006-01-02")
	case "daily":
		return true
	case "workday":
		return isWorkday(now)
	case "weekly":
		wd := int(now.Weekday()) // 0=周日
		for _, d := range a.Weekdays {
			if d == wd {
				return true
			}
		}
		return false
	}
	return false
}

// isWorkday 智能工作日：有官方假期数据时——调休补班日算上班，法定假日不算；
// 其余按周一~周五判断。无数据的年份（如未发布的 2028+）退化为普通周一~周五
func isWorkday(now time.Time) bool {
	c := holidayCalendarOf(now.Year())
	date := now.Format("2006-01-02")
	if _, ok := c.Workdays[date]; ok {
		return true // 调休补班的周末也要响
	}
	if _, ok := c.Holidays[date]; ok {
		return false // 法定假日不响
	}
	wd := int(now.Weekday())
	return wd >= 1 && wd <= 5
}

// webviewEnvDir 为辅助进程（弹框/挂件）生成独立的 WebView2 用户数据目录。
// 主进程与子进程共用同一 user data folder 会触发 WebView2 多进程锁冲突，
// 表现为白屏 / "The WebView2 process crashed" / Cross-process hang；
// 隔离后即使某个子进程缓存损坏，也只影响它自己的目录，主窗口不受牵连。
func webviewEnvDir(name string) string {
	if cfg, err := os.UserConfigDir(); err == nil {
		return filepath.Join(cfg, "定时闹钟GO", "wv-"+name)
	}
	return filepath.Join(dataDir(), "wv-"+name)
}

// childWebviewEnv 追加独立缓存目录的环境变量（在继承父进程环境的基础上覆盖）
func childWebviewEnv(name string) []string {
	return append(os.Environ(), "WEBVIEW2_USER_DATA_FOLDER="+webviewEnvDir(name))
}
