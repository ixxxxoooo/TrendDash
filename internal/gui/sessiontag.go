package gui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
)

// 交易时段标记:交易中 / 集合竞价 / 午休 / 盘后 / 休市 / 节假日。
// 由设置里「交易日历」的「显示交易时段标记」控制;期货与全球指数近乎全天交易,不显示。

// currentSession 当前时刻的 A 股交易时段(随 NowSig 刷新)。
func (m *Model) currentSession() core.Session { return m.Clock.SessionAt(m.NowSig.Get()) }

// sessionColor 标记颜色:进行中绿、集合竞价/盘后橙、其余灰。
func sessionColor(se core.Session) s.Color {
	switch {
	case se.Live():
		return colSysGreen
	case se.Warn():
		return colWarn
	}
	return colT2
}

// sessionTag 一个圆点 + 时段文字。showFor 为 false 时不显示(例如期货)。
func (m *Model) sessionTag(showFor bool, size float64) {
	if !showFor {
		return
	}
	ui.Show(func() bool { return m.PrefsSig.Get().SessionMark }, func() {
		ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
			statusDot(func() s.Color { return sessionColor(m.currentSession()) })
			ui.Text(func() string { return m.currentSession().Label() }).Style(s.FontSize(size), s.TextColor(colT2), s.NoWrap(true))
		})
	})
}
