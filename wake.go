//go:build windows

package main

import "time"

// startWakeLoop 睡眠唤醒守护（wakeEnabled 开启时生效）：
// 把 Windows 唤醒定时器设到下一个闹钟时刻 → 到点唤醒系统 → 调度器秒级 tick 自然触发响铃；
// 闹钟/设置变化经 pokeWake 通知重算。若唤醒失败或用户晚于闹钟手动唤醒，
// 调度器的 catchUpMissed 会补响 30 分钟内错过的闹钟。
func (a *App) startWakeLoop() {
	go func() {
		var h uintptr
		for {
			st := a.store.GetSettings()
			next := a.nextAlarmTime()
			if !st.WakeEnabled || next.IsZero() {
				cancelWakeTimer(h)
				h = 0
				<-a.wakeReset // 阻塞等下一次相关变化
				continue
			}
			cancelWakeTimer(h)
			h = setWakeTimer(next)
			if h == 0 {
				<-a.wakeReset // 设定失败（极少见）：等重试信号
				continue
			}
			waitWakeTimer(h) // 阻塞到唤醒时刻；期间收到 pokeWake 也无妨（缓冲信号保留，循环后立即重算）
			h = 0
			// 被唤醒：立即补查错过的闹钟（比等下一秒 tick 更快响应）
			a.scheduler.catchUpMissed(time.Now())
		}
	}()
}

// nextAlarmTime 计算所有启用闹钟里最近的一个未来触发时刻（无则返回零值）
func (a *App) nextAlarmTime() time.Time {
	now := time.Now()
	var best time.Time
	better := func(t time.Time) {
		if t.After(now) && (best.IsZero() || t.Before(best)) {
			best = t
		}
	}
	for _, al := range a.store.List() {
		if !al.Enabled {
			continue
		}
		h, m := parseTime(al.Time)
		if h < 0 {
			continue
		}
		today := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, now.Location())
		switch al.Repeat {
		case "daily":
			better(today)
			better(today.AddDate(0, 0, 1))
		case "once":
			d, err := time.ParseInLocation("2006-01-02", al.Date, now.Location())
			if err != nil {
				continue
			}
			better(time.Date(d.Year(), d.Month(), d.Day(), h, m, 0, 0, now.Location()))
		case "weekly":
			for i := 0; i < 8; i++ { // 覆盖未来一周内的匹配星期
				t := today.AddDate(0, 0, i)
				wd := int(t.Weekday())
				for _, d := range al.Weekdays {
					if d == wd {
						better(t)
						break
					}
				}
			}
		}
	}
	return best
}

// pokeWake 通知唤醒守护重算（非阻塞；缓冲 1，期间多次变化合并为一次重算）
func (a *App) pokeWake() {
	select {
	case a.wakeReset <- struct{}{}:
	default:
	}
}
