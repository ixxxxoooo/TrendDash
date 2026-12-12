package core

import (
	"fmt"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

// 交易时段标记:在 TradingClock.Phase(用于刷新调度,保持不变)之上,
// 再细分出「集合竞价 / 盘后 / 休市(含原因与下次开盘)」,专供界面展示。

// SessionKind 展示用的交易时段。
type SessionKind int

const (
	SessionTrading SessionKind = iota // 连续竞价中
	SessionPre                        // 集合竞价 09:15–09:30
	SessionLunch                      // 午间休市 11:30–13:00
	SessionPost                       // 盘后 15:00–15:30
	SessionClosed                     // 已收盘 / 夜间(交易日)
	SessionWeekend                    // 周末休市
	SessionHoliday                    // 法定节假日休市
)

// Session 某一时刻的时段详情。
type Session struct {
	Kind SessionKind
	// Holiday 节假日名称(仅 SessionHoliday)。
	Holiday string
	// NextOpen 下次开盘时间(休市 / 收盘后给出;交易中为零值)。
	NextOpen time.Time
}

const (
	preOpenMinute   = 9*60 + 15
	continuousStart = 9*60 + 30
	postCloseMinute = 15 * 60
	postEndMinute   = 15*60 + 30
)

// holidayNames 内置休市日表(含名称)。2026 年依据国务院办公厅放假安排与交易所休市通知;
// 新一年的安排随版本更新;另外 QuoteStore 会依据行情时间推断临时休市(MarketClosedToday)。
var holidayNames = map[string]string{
	"2026-01-01": "元旦", "2026-01-02": "元旦",
	"2026-02-16": "春节", "2026-02-17": "春节", "2026-02-18": "春节", "2026-02-19": "春节", "2026-02-20": "春节", "2026-02-23": "春节",
	"2026-04-06": "清明节",
	"2026-05-01": "劳动节", "2026-05-04": "劳动节", "2026-05-05": "劳动节",
	"2026-06-19": "端午节",
	"2026-09-25": "中秋节",
	"2026-10-01": "国庆节", "2026-10-02": "国庆节", "2026-10-05": "国庆节", "2026-10-06": "国庆节", "2026-10-07": "国庆节",
}

// HolidayName 返回休市日的名称;不是休市日返回空串。
func (c TradingClock) HolidayName(t time.Time) string {
	day := chinatime.DayString(t)
	if name, ok := holidayNames[day]; ok {
		return name
	}
	if c.Holidays[day] {
		return "休市日"
	}
	return ""
}

// SessionAt 给定时刻的展示用交易时段。
func (c TradingClock) SessionAt(t time.Time) Session {
	if chinatime.IsWeekend(t) {
		return Session{Kind: SessionWeekend, NextOpen: c.NextOpen(t)}
	}
	if !c.IsTradingDay(t) {
		return Session{Kind: SessionHoliday, Holiday: c.HolidayName(t), NextOpen: c.NextOpen(t)}
	}
	m := chinatime.MinuteOfDay(t)
	switch {
	case m < preOpenMinute:
		return Session{Kind: SessionClosed, NextOpen: c.NextOpen(t)}
	case m < continuousStart:
		return Session{Kind: SessionPre}
	case m < morningCloseMinute:
		return Session{Kind: SessionTrading}
	case m < afternoonOpenMinute:
		return Session{Kind: SessionLunch}
	case m < postCloseMinute:
		return Session{Kind: SessionTrading}
	case m < postEndMinute:
		return Session{Kind: SessionPost}
	}
	return Session{Kind: SessionClosed, NextOpen: c.NextOpen(t)}
}

// Label 时段的简短中文名,界面标记使用。
func (s Session) Label() string {
	switch s.Kind {
	case SessionTrading:
		return "交易中"
	case SessionPre:
		return "集合竞价 09:15–09:30"
	case SessionLunch:
		return "午间休市 11:30–13:00"
	case SessionPost:
		return "盘后 15:00–15:30"
	case SessionClosed:
		return "已收盘 · 下次开盘 " + nextOpenText(s.NextOpen)
	case SessionWeekend:
		return "休市 · 下次开盘 " + nextOpenText(s.NextOpen)
	case SessionHoliday:
		name := s.Holiday
		if name == "" {
			name = "休市日"
		}
		return "休市 · " + name + " · 下次开盘 " + nextOpenText(s.NextOpen)
	}
	return ""
}

// Live 是否应标为「进行中」(绿色标记)。
func (s Session) Live() bool { return s.Kind == SessionTrading }

// Warn 是否为需要提示的特殊时段(橙色标记)。
func (s Session) Warn() bool { return s.Kind == SessionPre || s.Kind == SessionPost }

// IsOpenForAlerts 提醒是否应当判断:仅连续竞价时段。
func (s Session) IsOpenForAlerts() bool { return s.Kind == SessionTrading }

var weekdayCN = [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}

func nextOpenText(t time.Time) string {
	if t.IsZero() {
		return "--"
	}
	l := chinatime.In(t)
	return fmt.Sprintf("%s %02d:%02d", weekdayCN[l.Weekday()], l.Hour(), l.Minute())
}
