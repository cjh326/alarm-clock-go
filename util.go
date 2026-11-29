package main

import (
	"crypto/rand"
	"encoding/hex"
	"strconv"
	"time"
)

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
