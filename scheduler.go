package main

import (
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
}

func NewScheduler(store *Store, app *App) *Scheduler {
	return &Scheduler{store: store, app: app}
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
			s.store.AppendHistory("fired", a.Title, "", now)
			if a.Repeat == "once" {
				// 一次性闹钟触发后自动停用，保留记录
				s.store.SetEnabled([]string{a.ID}, false)
				changed = true
			}
			go s.app.SpawnAlert(a)
		} else if a.Repeat == "workday" {
			// 工作日闹钟恰逢法定假日：记一条「假日跳过」，让用户看得到（去重靠 Kind+Title+分钟）
			if h, m := parseTime(a.Time); h >= 0 && now.Hour() == h && now.Minute() == m && !isWorkday(now) {
				s.store.AppendHistory("skipped", a.Title, "法定假日自动跳过", now)
			}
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
				s.store.AppendHistory("catchup", a.Title, "睡眠中错过，自动补响", t)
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
