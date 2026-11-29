package main

import (
	"time"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Scheduler 每秒对齐检查一次，触发到点的闹钟
type Scheduler struct {
	store *Store
	app   *App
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
