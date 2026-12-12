package gui

import (
	"context"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ixxxxoooo/TrendDash/internal/core"
)

// ForceRefresh 立刻重新取一次全部行情:不受 1.5 秒节流限制,
// 若已有刷新在途,等它结束后再来一次,保证拿到的是点击之后的数据。
func (m *Model) ForceRefresh() {
	go m.Store.Refresh(context.Background(), core.ReasonForce)
}

// trackDetailSym 登记 / 注销一个打开着详情的标的(delta=+1 / -1)。
func (m *Model) trackDetailSym(full string, delta int) {
	m.detailSymMu.Lock()
	defer m.detailSymMu.Unlock()
	if m.detailSyms == nil {
		m.detailSyms = map[string]int{}
	}
	m.detailSyms[full] += delta
	if m.detailSyms[full] <= 0 {
		delete(m.detailSyms, full)
	}
}

// quoteFailBanner 详情里没有拿到行情时的提示条:
// 刷新中显示「正在获取行情…」;刷新结束仍没有则提示失败并给出「重试」。
func (m *Model) quoteFailBanner(q *ui.Signal[QuoteVM], onRefresh func()) {
	ui.Show(func() bool { return !q.Get().OK }, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.MarginTop(6),
			s.PaddingX(10), s.PaddingY(6), s.Radius(8), s.Background(colAccentSoft), s.TextColor(colT1),
		).Children(func() {
			ui.Icon(icon("antenna")).Style(s.Width(13), s.Height(13), s.TextColor(colWarn), s.NoShrink(true))
			ui.Text(func() string {
				st := m.StatusSig.Get()
				if st.Refreshing || st.LastUpdate.IsZero() {
					return "正在获取行情…"
				}
				return "行情暂未获取到(数据源无响应或不支持该标的),可点右侧重试"
			}).Style(s.FontSize(12), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			textBtn("重试", btnOpt{small: true}, onRefresh)
		})
	})
}
