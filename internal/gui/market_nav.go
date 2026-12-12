package gui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// marketEntry 分类栏顶部的「市场」入口。
type marketEntry struct {
	View, Name, Icon string
}

var marketEntries = []marketEntry{
	{ViewBoard, "看板", "chart"},
	{ViewNews, "快讯", "news"},
	{ViewLimit, "涨跌停", "bolt"},
	{ViewLHB, "龙虎榜", "rank"},
}

func (m *Model) inMarketView() bool {
	switch m.View.Get() {
	case ViewBoard, ViewNews, ViewLimit, ViewLHB:
		return true
	default:
		return false
	}
}

// openMarket 切换到市场看板 / 快讯 / 龙虎榜。
func (m *Model) openMarket(st *mainState, view string) {
	m.View.Set(view)
	st.filter.Set("")
	st.sortOpen.Set(false)
	st.titleOpen.Set(false)
	m.Settings.Set(false)
	if view == ViewNews && m.svc != nil && m.svc.News != nil {
		m.svc.News.MarkAllRead()
		m.syncNewsUnread()
	}
}

func (m *Model) syncNewsUnread() {
	n := 0
	if m.svc != nil && m.svc.News != nil {
		n = m.svc.News.Unread()
	}
	if m.NewsUnread != nil {
		m.NewsUnread.Set(n)
	}
}

func catHeadLabel(title string) {
	ui.Text(title).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colT2), s.PaddingX(8), s.PaddingTop(2), s.PaddingBottom(4))
}

// nbadge 快讯未读角标。
func nbadge(n int) {
	if n <= 0 {
		return
	}
	txt := func() string {
		if n > 99 {
			return "99+"
		}
		return fmt.Sprint(n)
	}
	ui.Text(txt).Style(
		s.MinWidth(16), s.Height(16), s.PaddingX(4), s.Radius(8),
		s.FontSize(10), s.FontWeight(s.Semibold), s.LineHeight(1.65), s.TextAlign(s.Center),
		s.Background(colDanger), s.TextColor(colWhite), tnum,
	)
}
