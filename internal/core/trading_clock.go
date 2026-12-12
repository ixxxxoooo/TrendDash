package core

import (
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

// TradingClock A 股交易时段判定。
type TradingClock struct {
	Holidays map[string]bool
}

const (
	openMinute          = 9*60 + 15
	morningCloseMinute  = 11*60 + 30
	afternoonOpenMinute = 13 * 60
	closeMinute         = 15*60 + 5
)

// builtinHolidays 内置休市日集合,由 session.go 的 holidayNames(含名称)派生。
var builtinHolidays = func() map[string]bool {
	m := make(map[string]bool, len(holidayNames))
	for day := range holidayNames {
		m[day] = true
	}
	return m
}()

// NewTradingClock 返回带内置休市日表的时钟。
func NewTradingClock() TradingClock {
	h := make(map[string]bool, len(builtinHolidays))
	for k, v := range builtinHolidays {
		h[k] = v
	}
	return TradingClock{Holidays: h}
}

func (c TradingClock) holidaySet() map[string]bool {
	if len(c.Holidays) > 0 {
		return c.Holidays
	}
	return builtinHolidays
}

// IsTradingDay 是否为交易日(非周末且不在休市日表)。
func (c TradingClock) IsTradingDay(t time.Time) bool {
	if chinatime.IsWeekend(t) {
		return false
	}
	return !c.holidaySet()[chinatime.DayString(t)]
}

// Phase 给定时刻所处的市场阶段。
func (c TradingClock) Phase(t time.Time) MarketPhase {
	if !c.IsTradingDay(t) {
		return PhaseClosed
	}
	m := chinatime.MinuteOfDay(t)
	switch {
	case m >= openMinute && m < morningCloseMinute:
		return PhaseTrading
	case m >= morningCloseMinute && m < afternoonOpenMinute:
		return PhaseLunch
	case m >= afternoonOpenMinute && m < closeMinute:
		return PhaseTrading
	default:
		return PhaseClosed
	}
}

// NextOpen 下一次开盘(9:15);当天未开盘则为当天,否则顺延至下一交易日。
func (c TradingClock) NextOpen(after time.Time) time.Time {
	for offset := 0; offset < 20; offset++ {
		candidate := chinatime.DateOnDay(after, openMinute, offset)
		if candidate.After(after) && c.IsTradingDay(candidate) {
			return candidate
		}
	}
	return chinatime.DateOnDay(after, openMinute, 1)
}

// SecondsToNextBoundary 距离下一个阶段边界的时长;非交易日则为距下次开盘。
func (c TradingClock) SecondsToNextBoundary(from time.Time) time.Duration {
	if c.IsTradingDay(from) {
		m := chinatime.MinuteOfDay(from)
		bounds := []int{openMinute, morningCloseMinute, afternoonOpenMinute, closeMinute}
		for _, b := range bounds {
			if b > m {
				next := chinatime.DateOnDay(from, b, 0)
				return next.Sub(from)
			}
		}
	}
	return c.NextOpen(from).Sub(from)
}

// FuturesMayBeOpen 期货/外盘是否可能处于交易中(宽窗口:周一 06:00 至周六 05:00 上海时间)。
func (c TradingClock) FuturesMayBeOpen(t time.Time) bool {
	l := chinatime.In(t)
	weekday := int(l.Weekday()) // 0=周日
	m := chinatime.MinuteOfDay(t)
	switch weekday {
	case 0:
		return false
	case 1:
		return m >= 6*60
	case 6:
		return m < 5*60
	default:
		return true
	}
}
