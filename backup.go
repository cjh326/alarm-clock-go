package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ---------- 数据备份 / 恢复 ----------

// backupData 备份文件内容（单文件 JSON，人类可读，导入即整体替换）
type backupData struct {
	Version   int         `json:"version"` // 备份格式版本，当前 1
	App       string      `json:"app"`
	ExportedAt string     `json:"exportedAt"`
	Alarms    []Alarm     `json:"alarms"`
	Settings  *Settings   `json:"settings,omitempty"`
	Notes     []Note      `json:"notes"`
	Countdays []Countday  `json:"countdays,omitempty"` // 倒数日（版本兼容：旧备份无此字段）
}

const backupVersion = 1

// ExportBackup 导出备份：弹出保存对话框，把闹钟+设置+备忘录写成一个 JSON 文件
func (a *App) ExportBackup() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("应用未就绪")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: fmt.Sprintf("定时闹钟GO-备份-%s.json", time.Now().Format("20060102-1504")),
		Filters: []runtime.FileFilter{
			{DisplayName: "定时闹钟GO 备份 (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil // 用户取消
	}
	data := a.collectBackup()
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, b, 0644); err != nil {
		return "", err
	}
	return path, nil
}

// collectBackup 汇总当前全部数据（闹钟+设置+备忘录）为备份结构
func (a *App) collectBackup() backupData {
	s := a.store
	s.mu.Lock()
	alarms := make([]Alarm, len(s.alarms))
	copy(alarms, s.alarms)
	notes := make([]Note, len(s.notes))
	copy(notes, s.notes)
	countdays := make([]Countday, len(s.countdays))
	copy(countdays, s.countdays)
	st := s.settings
	s.mu.Unlock()
	return backupData{
		Version:    backupVersion,
		App:        "定时闹钟GO",
		ExportedAt: time.Now().Format("2006-01-02 15:04:05"),
		Alarms:     alarms,
		Settings:   &st,
		Notes:      notes,
		Countdays:  countdays,
	}
}

// autoBackup 每天第一次启动时静默备份到数据目录 backups/，保留最近 10 份
func (a *App) autoBackup() {
	defer func() { _ = recover() }() // 备份失败绝不能影响主流程
	dir := filepath.Join(dataDir(), "backups")
	if os.MkdirAll(dir, 0755) != nil {
		return
	}
	today := time.Now().Format("20060102")
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "backup-"+today) {
			return // 今天已备份过
		}
	}
	b, err := json.MarshalIndent(a.collectBackup(), "", "  ")
	if err != nil {
		return
	}
	path := filepath.Join(dir, fmt.Sprintf("backup-%s-%s.json", today, time.Now().Format("150405")))
	if os.WriteFile(path, b, 0644) != nil {
		return
	}
	// 只保留最近 10 份
	ents, _ = os.ReadDir(dir)
	var names []string
	for _, e := range ents {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	if len(names) > 10 {
		for _, n := range names[:len(names)-10] {
			_ = os.Remove(filepath.Join(dir, n))
		}
	}
}

// ImportBackup 导入恢复：选择备份文件，整体替换当前闹钟+设置+备忘录。
// 返回摘要文案（"导入 N 个闹钟、M 条备忘"）；取消/失败返回错误
// onShutdown 应用退出时再静默备份一次：保证磁盘上永远有"上一次正常退出"的完整快照，
// 万一数据被僵尸实例/异常覆盖也能从最近一份找回
func (a *App) onShutdown(ctx context.Context) {
	a.autoBackup()
}

func (a *App) ImportBackup() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("应用未就绪")
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择备份文件",
		Filters: []runtime.FileFilter{
			{DisplayName: "定时闹钟GO 备份 (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil // 用户取消
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %v", err)
	}
	var data backupData
	if err := json.Unmarshal(b, &data); err != nil {
		return "", fmt.Errorf("不是有效的备份文件")
	}
	if data.Version <= 0 || (data.App != "" && data.App != "定时闹钟GO") {
		return "", fmt.Errorf("不是有效的备份文件")
	}
	if data.Alarms == nil && data.Notes == nil {
		return "", fmt.Errorf("备份内容为空")
	}

	s := a.store
	s.mu.Lock()
	if data.Alarms != nil {
		s.alarms = data.Alarms
		s.saveAlarmsLocked()
	}
	if data.Settings != nil {
		st := *data.Settings
		if st.Volume < 0 || st.Volume > 1 {
			st.Volume = 0.8
		}
		if st.AutoStopMin == 0 {
			st.AutoStopMin = 3
		}
		s.settings = st
		s.saveSettingsLocked()
	}
	if data.Notes != nil {
		s.notes = data.Notes
		s.saveNotesLocked()
	}
	if data.Countdays != nil {
		s.countdays = data.Countdays
		s.saveCountdaysLocked()
	}
	s.mu.Unlock()

	a.pokeWake()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "alarms:changed")
	}
	return fmt.Sprintf("已恢复 %d 个闹钟、%d 条备忘（含设置）", len(data.Alarms), len(data.Notes)), nil
}
