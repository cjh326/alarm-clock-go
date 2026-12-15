package main

import (
	"strings"
	"time"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// missedGrace 补响宽限：睡眠错过但距今不超过该时长的闹钟会被补响，更早的静默跳过
const missedGrace = 30 * time.Minute

// Scheduler 每秒对齐检查一次，触发到点的闹钟
type Scheduler struct {
	store     *Store
	app       *App
	lastCheck time.Time // 上次检查时刻；检测时钟跳跃（睡眠恢复）用
	cdAlerted map[string]string // 倒数日提醒去重：id -> 已提醒的日期 "2006-01-02"
}

func NewScheduler(store *Store, app *App) *Scheduler {
	return &Scheduler{store: store, app: app, cdAlerted: map[string]string{}}
}

func (s *Scheduler) Run() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for now := range ticker.C {
		s.check(now)
	}
}

func (s *Scheduler) check(now time.Time) {
	// 时钟跳跃 >90 秒 = 系统刚从睡眠/挂起恢复 → 补查错过的闹钟
	if !s.lastCheck.IsZero() && now.Sub(s.lastCheck) > 90*time.Second {
		s.catchUpMissed(now)
	}
	s.lastCheck = now

	// 处理挂件/弹框等子进程发来的倒计时命令（取消 / 再来 N 分钟）
	s.app.processCdCmds()

	// 倒数日当天提醒：每天提醒一次（软件当天任意时段运行到就会弹）
	s.checkCountdays(now)

	changed := false
	for _, a := range s.store.List() {
		if !a.Enabled {
			continue
		}
		// 同一分钟内已触发过则跳过
		if a.LastFired == now.Format("2006-01-02 15:04") {
			continue
		}
		if matchAlarm(a, now) {
			s.store.MarkFired(a.ID, now)
			if a.Repeat == "once" {
				// 一次性闹钟触发后自动停用，保留记录
				s.store.SetEnabled([]string{a.ID}, false)
				changed = true
			}
			go s.app.SpawnAlert(a)
		}
	}
	if changed {
		// 通知前端刷新列表（一次性闹钟触发后状态变化）
		if s.app.ctx != nil {
			runtime.EventsEmit(s.app.ctx, "alarms:changed")
		}
	}
}

// catchUpMissed 补响宽限期（30 分钟）内错过（睡眠期间）的闹钟；更早的静默跳过。
// 睡眠唤醒守护唤醒后也会主动调用一次，不等下一秒 tick。
func (s *Scheduler) catchUpMissed(now time.Time) {
	start := now.Add(-missedGrace).Truncate(time.Minute)
	changed := false
	for _, a := range s.store.List() {
		if !a.Enabled {
			continue
		}
		for t := start; !t.After(now); t = t.Add(time.Minute) {
			if a.LastFired == t.Format("2006-01-02 15:04") {
				continue
			}
			if matchAlarm(a, t) {
				s.store.MarkFired(a.ID, t)
				if a.Repeat == "once" {
					s.store.SetEnabled([]string{a.ID}, false)
					changed = true
				}
				go s.app.SpawnAlert(a)
				break // 该闹钟已补响，不用再扫更早的分钟槽
			}
		}
	}
	if changed && s.app.ctx != nil {
		runtime.EventsEmit(s.app.ctx, "alarms:changed")
	}
}

// checkCountdays 倒数日当天提醒：
//   - Times 非空：当天逐个指定时间点弹框（HH:MM 到点即弹，错过开机后补弹），按「id|日期|时间」去重
//   - Times 为空：保持旧行为——当天第一次 tick 就弹，按「id|日期」去重
func (s *Scheduler) checkCountdays(now time.Time) {
	today := now.Format("2006-01-02")
	hm := now.Format("15:04")
	for _, c := range s.store.ListCountdays() {
		if countdayDaysUntil(c, now) != 0 {
			continue
		}
		if len(c.Times) > 0 {
			// 指定时间模式：每个时间点独立提醒（上午一次晚上一次才有意义）
			for _, t := range c.Times {
				key := c.ID + "|" + today + "|" + t
				if s.cdAlerted[key] == today {
					continue // 这个时间点今天已提醒过
				}
				if hm < t {
					continue // 还没到点（HH:MM 字符串比较即时间比较）
				}
				s.cdAlerted[key] = today
				s.app.SpawnAlert(Alarm{
					ID:    "cntd-" + c.ID + "-" + today + "-" + strings.ReplaceAll(t, ":", ""),
					Title: "📅 " + c.Title,
					Note:  "今天是「" + c.Title + "」的日子！",
				})
			}
			continue
		}
		// 默认模式（未指定时间）：当天自动提醒一次
		if s.cdAlerted[c.ID] == today {
			continue
		}
		s.cdAlerted[c.ID] = today
		s.app.SpawnAlert(Alarm{
			ID:    "cntd-" + c.ID + "-" + today,
			Title: "📅 " + c.Title,
			Note:  "今天是「" + c.Title + "」的日子！",
		})
	}
}
