package main

import (
	"sort"
	"time"
)

// Countday 倒数日条目：一个重要日子，显示「还有 / 已过」多少天
type Countday struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Date         string   `json:"date"`        // 目标日 2006-01-02
	RepeatYearly bool     `json:"repeatYearly"` // 每年重复（生日/纪念日：自动按最近的周年计算）
	Times        []string `json:"times,omitempty"` // 当天提醒时间列表 HH:MM；空 = 当天自动提醒一次（旧行为）
	Pinned       bool     `json:"pinned"`       // 置顶
	CreatedAt    string   `json:"createdAt"`    // 2006-01-02 15:04:05
}

// ── Store 存储 ──

func (s *Store) countdaysFile() string { return s.dir + "/countdays.json" }

func (s *Store) loadCountdays() {
	loadJSONFile(s.countdaysFile(), &s.countdays)
}

func (s *Store) saveCountdaysLocked() {
	writeJSONFileAtomic(s.countdaysFile(), s.countdays)
}

// ── 绑定方法 ──

// ListCountdays 全部倒数日副本（内部/调度器用，调用方无需加锁）
func (s *Store) ListCountdays() []Countday {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Countday, len(s.countdays))
	copy(out, s.countdays)
	return out
}

// GetCountdays 全部倒数日（置顶优先，其次即将到来的按日期升序，已过去的按日期降序）
func (a *App) GetCountdays() []Countday {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Countday, len(s.countdays))
	copy(out, s.countdays)
	sortCountdays(out, time.Now())
	return out
}

// SaveCountday 新建或更新倒数日（id 为空=新建）
func (a *App) SaveCountday(c Countday) Countday {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.ID == "" {
		c.ID = newID()
		c.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
		s.countdays = append(s.countdays, c)
		s.saveCountdaysLocked()
		return c
	}
	for i := range s.countdays {
		if s.countdays[i].ID == c.ID {
			c.CreatedAt = s.countdays[i].CreatedAt
			s.countdays[i] = c
			s.saveCountdaysLocked()
			return c
		}
	}
	c.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	s.countdays = append(s.countdays, c)
	s.saveCountdaysLocked()
	return c
}

// DeleteCountdays 批量删除倒数日
func (a *App) DeleteCountdays(ids []string) bool {
	s := a.store
	s.mu.Lock()
	defer s.mu.Unlock()
	del := map[string]bool{}
	for _, id := range ids {
		del[id] = true
	}
	out := s.countdays[:0]
	removed := false
	for _, c := range s.countdays {
		if del[c.ID] {
			removed = true
			continue
		}
		out = append(out, c)
	}
	if removed {
		s.countdays = out
		s.saveCountdaysLocked()
	}
	return removed
}

// ── 天数计算 ──

// countdayTargetDate 某倒数日在 today 视角下的「目标日」：
// 每年重复的取最近的周年（今天之后含今天的下一个同月同日）；
// 不重复的取原日期本身。
func countdayTargetDate(c Countday, today time.Time) time.Time {
	t0 := truncateDay(today)
	d, err := time.ParseInLocation("2006-01-02", c.Date, time.Local)
	if err != nil {
		return t0
	}
	d = truncateDay(d)
	if !c.RepeatYearly {
		return d
	}
	// 周年：原日期的月-日搬到今年；若今年已过（不含今天）则搬明年
	for y := t0.Year(); y <= t0.Year()+1; y++ {
		next := time.Date(y, d.Month(), d.Day(), 0, 0, 0, 0, time.Local)
		if !next.Before(t0) {
			return next
		}
	}
	return d
}

// countdayDaysUntil 距离目标日的天数：今天=0，未来=正数，过去=负数（周年已折算）
func countdayDaysUntil(c Countday, today time.Time) int {
	target := countdayTargetDate(c, today)
	return int(truncateDay(target).Sub(truncateDay(today)).Hours() / 24)
}

func truncateDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func sortCountdays(list []Countday, today time.Time) {
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.Pinned != b.Pinned {
			return a.Pinned // 置顶在前
		}
		da, db := countdayDaysUntil(a, today), countdayDaysUntil(b, today)
		if (da >= 0) != (db >= 0) {
			return da >= 0 // 未来/今天在前，已过去在后
		}
		if da >= 0 {
			return da < db // 未来：越近越靠前
		}
		return da > db // 已过去：越近越靠前
	})
}
