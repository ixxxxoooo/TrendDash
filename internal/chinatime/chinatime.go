// Package chinatime 提供东八区(Asia/Shanghai)时间工具:
// A 股所有时间判断与行情时间解析都基于它,与运行机器所在时区无关。
//
// @author ixxxxoooo
package chinatime

import (
	"strings"
	"time"
)

// Zone 是东八区时区;系统缺少时区库时退化为固定偏移。
var Zone = func() *time.Location {
	if l, err := time.LoadLocation("Asia/Shanghai"); err == nil {
		return l
	}
	return time.FixedZone("CST", 8*3600)
}()

// In 把时间转换到东八区。
func In(t time.Time) time.Time { return t.In(Zone) }

// Date 由年月日时分秒构造东八区时间。
func Date(year int, month time.Month, day, hour, minute, second int) time.Time {
	return time.Date(year, month, day, hour, minute, second, 0, Zone)
}

// ParseCompact 解析紧凑时间串:yyyyMMddHHmmss(14 位)、yyyyMMddHHmm(12 位)或 yyyyMMdd(8 位);
// 其中的非数字字符会被忽略。
//
// 返回值:解析成功的时间与是否成功。
func ParseCompact(text string) (time.Time, bool) {
	var digits []int
	for _, r := range text {
		if r >= '0' && r <= '9' {
			digits = append(digits, int(r-'0'))
		}
	}
	n := len(digits)
	if n != 14 && n != 12 && n != 8 {
		return time.Time{}, false
	}
	num := func(from, length int) int {
		v := 0
		for _, d := range digits[from : from+length] {
			v = v*10 + d
		}
		return v
	}
	y, mo, d := num(0, 4), num(4, 2), num(6, 2)
	h, mi, s := 0, 0, 0
	if n >= 12 {
		h, mi = num(8, 2), num(10, 2)
	}
	if n == 14 {
		s = num(12, 2)
	}
	if mo < 1 || mo > 12 || d < 1 || d > 31 || h > 24 || mi > 59 || s > 59 {
		return time.Time{}, false
	}
	return Date(y, time.Month(mo), d, h, mi, s), true
}

// ParseDayTime 解析日期串与时间串,如 "2026-10-15" + "15:34:59"。
func ParseDayTime(day, clock string) (time.Time, bool) {
	return ParseCompact(digitsOf(day) + digitsOf(clock))
}

// digitsOf 只保留数字字符。
func digitsOf(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// DayString 返回 yyyy-MM-dd 形式的东八区日期串。
func DayString(t time.Time) string { return In(t).Format("2006-01-02") }

// MinuteOfDay 返回东八区当天已过去的分钟数(0...1439)。
func MinuteOfDay(t time.Time) int {
	l := In(t)
	return l.Hour()*60 + l.Minute()
}

// IsWeekend 是否周末(东八区)。
func IsWeekend(t time.Time) bool {
	w := In(t).Weekday()
	return w == time.Saturday || w == time.Sunday
}

// DateOnDay 返回 t 所在东八区日期加上 addingDays 天后,零点之后第 minutes 分钟的时间。
func DateOnDay(t time.Time, minutes, addingDays int) time.Time {
	l := In(t)
	start := time.Date(l.Year(), l.Month(), l.Day()+addingDays, 0, 0, 0, 0, Zone)
	return start.Add(time.Duration(minutes) * time.Minute)
}

// IsSameDay 两个时间是否为东八区同一天。
func IsSameDay(a, b time.Time) bool { return DayString(a) == DayString(b) }

// StripDash 去掉日期串里的连字符:2026-10-15 -> 20261015。
func StripDash(day string) string { return strings.ReplaceAll(day, "-", "") }
