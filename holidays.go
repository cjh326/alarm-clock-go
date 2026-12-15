package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Holiday 单个假期条目（数据来源：国务院办公厅历年部分节假日安排通知）
type Holiday struct {
	Name     string   `json:"name"`
	Start    string   `json:"start"`              // 2006-01-02
	End      string   `json:"end"`                // 2006-01-02
	Days     int      `json:"days"`               // 放假总天数
	Workdays []string `json:"workdays,omitempty"` // 调休上班日（如 "2.14（周六）"）
}

// holidayData 官方放假安排。新一年安排通常于前一年 11 月发布，届时在此追加即可
var holidayData = map[int][]Holiday{
	2025: {
		{Name: "元旦", Start: "2025-01-01", End: "2025-01-01", Days: 1},
		{Name: "春节", Start: "2025-01-28", End: "2025-02-04", Days: 8, Workdays: []string{"1.26（周日）", "2.8（周六）"}},
		{Name: "清明节", Start: "2025-04-04", End: "2025-04-06", Days: 3},
		{Name: "劳动节", Start: "2025-05-01", End: "2025-05-05", Days: 5, Workdays: []string{"4.27（周日）"}},
		{Name: "端午节", Start: "2025-05-31", End: "2025-06-02", Days: 3},
		{Name: "国庆节·中秋节", Start: "2025-10-01", End: "2025-10-08", Days: 8, Workdays: []string{"9.28（周日）", "10.11（周六）"}},
	},
	2026: {
		{Name: "元旦", Start: "2026-01-01", End: "2026-01-03", Days: 3, Workdays: []string{"1.4（周日）"}},
		{Name: "春节", Start: "2026-02-15", End: "2026-02-23", Days: 9, Workdays: []string{"2.14（周六）", "2.28（周六）"}},
		{Name: "清明节", Start: "2026-04-04", End: "2026-04-06", Days: 3},
		{Name: "劳动节", Start: "2026-05-01", End: "2026-05-05", Days: 5, Workdays: []string{"5.9（周六）"}},
		{Name: "端午节", Start: "2026-06-19", End: "2026-06-21", Days: 3},
		{Name: "中秋节", Start: "2026-09-25", End: "2026-09-27", Days: 3},
		{Name: "国庆节", Start: "2026-10-01", End: "2026-10-07", Days: 7, Workdays: []string{"9.20（周日）", "10.10（周六）"}},
	},
	2027: { // 国办发明电〔2026〕10号，2026-11-05 发布
		{Name: "元旦", Start: "2027-01-01", End: "2027-01-03", Days: 3},
		{Name: "春节", Start: "2027-02-05", End: "2027-02-13", Days: 9, Workdays: []string{"1.31（周日）", "2.14（周日）"}},
		{Name: "清明节", Start: "2027-04-03", End: "2027-04-05", Days: 3},
		{Name: "劳动节", Start: "2027-05-01", End: "2027-05-05", Days: 5, Workdays: []string{"5.8（周六）"}},
		{Name: "端午节", Start: "2027-06-09", End: "2027-06-09", Days: 1},
		{Name: "中秋节", Start: "2027-09-15", End: "2027-09-15", Days: 1},
		{Name: "国庆节", Start: "2027-10-01", End: "2027-10-07", Days: 7, Workdays: []string{"9.26（周日）", "10.9（周六）"}},
	},
}

// HolidayView 带状态与倒计时的展示视图
type HolidayView struct {
	Name      string   `json:"name"`
	Start     string   `json:"start"`
	End       string   `json:"end"`
	Days      int      `json:"days"`
	Workdays  []string `json:"workdays,omitempty"`
	Status    string   `json:"status"`    // past=已过 / active=假期中 / upcoming=未到
	DaysUntil int      `json:"daysUntil"` // upcoming：距开始自然日天数；active：0
}

// ---------- 联网假期数据（2028+ 未内置年份自动拉取，内置数据兜底） ----------

// extraHolidayFile 联网拉取到的假期数据缓存（格式同内置 holidayData）
func extraHolidayFile() string { return filepath.Join(dataDir(), "holidays-extra.json") }

var (
	extraHolidayMu   sync.Mutex
	extraHolidayData = map[int][]Holiday{}
)

// loadExtraHolidays 启动时加载本地缓存（在 refreshHolidays 之前调用）
func loadExtraHolidays() {
	b, err := os.ReadFile(extraHolidayFile())
	if err != nil {
		return
	}
	var m map[int][]Holiday
	if json.Unmarshal(b, &m) == nil {
		extraHolidayMu.Lock()
		extraHolidayData = m
		extraHolidayMu.Unlock()
	}
}

// getHolidayData 某年假期数据：联网更新的优先，其次内置
func getHolidayData(year int) []Holiday {
	extraHolidayMu.Lock()
	list := extraHolidayData[year]
	extraHolidayMu.Unlock()
	if len(list) > 0 {
		return list
	}
	return holidayData[year]
}

// refreshHolidays 从 holiday-cn（GitHub 开源项目，紧跟官方通知更新）拉取当年+次年数据。
// 始终刷新（国务院发布新修订/调整时自动同步到缓存），失败静默用内置兜底，不影响任何功能
func refreshHolidays() {
	thisYear := time.Now().Year()
	client := &http.Client{Timeout: 8 * time.Second}
	fetched := map[int][]Holiday{}
	for _, y := range []int{thisYear, thisYear + 1} {
		hs, ok := fetchHolidayYear(client, y, "https://raw.githubusercontent.com/NateScarlet/holiday-cn/master/%d.json")
		if !ok {
			// 直连失败换 jsdelivr 镜像再试一次
			hs, ok = fetchHolidayYear(client, y, "https://cdn.jsdelivr.net/gh/NateScarlet/holiday-cn@master/%d.json")
		}
		if ok {
			fetched[y] = hs
		}
	}
	if len(fetched) == 0 {
		return
	}
	extraHolidayMu.Lock()
	for y, hs := range fetched {
		extraHolidayData[y] = hs
	}
	b, _ := json.MarshalIndent(extraHolidayData, "", "  ")
	extraHolidayMu.Unlock()
	_ = os.WriteFile(extraHolidayFile(), b, 0644)
}

// fetchHolidayYear 拉取某年 holiday-cn JSON 并解析成内置 Holiday 格式
func fetchHolidayYear(client *http.Client, year int, urlFmt string) ([]Holiday, bool) {
	resp, err := client.Get(fmt.Sprintf(urlFmt, year))
	if err != nil {
		return nil, false
	}
	b, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil || resp.StatusCode != 200 {
		return nil, false
	}
	var doc struct {
		Days []struct {
			Name     string `json:"name"`
			Date     string `json:"date"`
			IsOffDay bool   `json:"isOffDay"`
		} `json:"days"`
	}
	if json.Unmarshal(b, &doc) != nil || len(doc.Days) == 0 {
		return nil, false
	}
	// 连续放假日合并成一条 Holiday；补班日转成内置格式 "1.31（周日）"
	type runT struct{ name, start, end string }
	var runs []runT
	var workdays []string
	for _, d := range doc.Days {
		if d.IsOffDay {
			if n := len(runs); n > 0 && nextDayStr(runs[n-1].end) == d.Date {
				runs[n-1].end = d.Date
			} else {
				runs = append(runs, runT{d.Name, d.Date, d.Date})
			}
		} else {
			if t, err := time.ParseInLocation("2006-01-02", d.Date, time.Local); err == nil {
				wd := ""
				switch t.Weekday() {
				case time.Sunday:
					wd = "周日"
				case time.Saturday:
					wd = "周六"
				}
				if wd != "" {
					workdays = append(workdays, fmt.Sprintf("%d.%d（%s）", int(t.Month()), t.Day(), wd))
				} else {
					workdays = append(workdays, fmt.Sprintf("%d.%d", int(t.Month()), t.Day()))
				}
			}
		}
	}
	var hs []Holiday
	for _, r := range runs {
		s, e1 := time.ParseInLocation("2006-01-02", r.start, time.Local)
		e, e2 := time.ParseInLocation("2006-01-02", r.end, time.Local)
		if e1 != nil || e2 != nil {
			continue
		}
		hs = append(hs, Holiday{Name: r.name, Start: r.start, End: r.end, Days: int(e.Sub(s).Hours()/24) + 1, Workdays: workdays})
	}
	return hs, len(hs) > 0
}

func nextDayStr(date string) string {
	t, err := time.ParseInLocation("2006-01-02", date, time.Local)
	if err != nil {
		return ""
	}
	return t.AddDate(0, 0, 1).Format("2006-01-02")
}

// GetHolidayYears 有官方安排数据的年份列表（降序，含联网更新的）
func (a *App) GetHolidayYears() []int {
	extraHolidayMu.Lock()
	yearsSet := map[int]bool{}
	for y := range holidayData {
		yearsSet[y] = true
	}
	for y := range extraHolidayData {
		yearsSet[y] = true
	}
	extraHolidayMu.Unlock()
	years := make([]int, 0, len(yearsSet))
	for y := range yearsSet {
		years = append(years, y)
	}
	for i := 0; i < len(years); i++ {
		for j := i + 1; j < len(years); j++ {
			if years[j] > years[i] {
				years[i], years[j] = years[j], years[i]
			}
		}
	}
	return years
}

// GetHolidays 某年放假安排（含状态与倒计时，按开始日期升序）
func (a *App) GetHolidays(year int) []HolidayView {
	list := getHolidayData(year)
	if len(list) == 0 {
		return []HolidayView{}
	}
	today := time.Now()
	todayDay := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
	out := make([]HolidayView, 0, len(list))
	for _, h := range list {
		v := HolidayView{Name: h.Name, Start: h.Start, End: h.End, Days: h.Days, Workdays: h.Workdays, Status: "past"}
		start, e1 := time.ParseInLocation("2006-01-02", h.Start, time.Local)
		end, e2 := time.ParseInLocation("2006-01-02", h.End, time.Local)
		if e1 != nil || e2 != nil {
			continue
		}
		switch {
		case todayDay.Before(start):
			v.Status = "upcoming"
			v.DaysUntil = int(start.Sub(todayDay).Hours() / 24)
		case !todayDay.After(end):
			v.Status = "active"
		}
		out = append(out, v)
	}
	return out
}

// HolidayCalendar 某年逐日标记（月历视图用）
type HolidayCalendar struct {
	Holidays map[string]string `json:"holidays"` // "2027-01-01" -> "元旦"
	Workdays map[string]string `json:"workdays"` // "2027-01-31" -> "春节"（调休上班）
}

// holidayCalendarOf 包级：某年逐日放假/调休标记（调度器判工作日也用它）
func holidayCalendarOf(year int) HolidayCalendar {
	c := HolidayCalendar{Holidays: map[string]string{}, Workdays: map[string]string{}}
	for _, h := range getHolidayData(year) {
		start, e1 := time.ParseInLocation("2006-01-02", h.Start, time.Local)
		end, e2 := time.ParseInLocation("2006-01-02", h.End, time.Local)
		if e1 != nil || e2 != nil {
			continue
		}
		for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
			c.Holidays[d.Format("2006-01-02")] = h.Name
		}
		for _, w := range h.Workdays {
			// 形如 "1.31（周日）" → "2027-01-31"
			var mo, dy int
			if n, _ := fmt.Sscanf(w, "%d.%d", &mo, &dy); n == 2 && mo >= 1 && mo <= 12 && dy >= 1 && dy <= 31 {
				c.Workdays[fmt.Sprintf("%04d-%02d-%02d", year, mo, dy)] = h.Name
			}
		}
	}
	return c
}

// GetHolidayCalendar 某年逐日放假/调休标记，供月历渲染休/班角标
func (a *App) GetHolidayCalendar(year int) HolidayCalendar {
	return holidayCalendarOf(year)
}
