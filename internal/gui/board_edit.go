package gui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

var boardEditMods = []struct {
	ID, Title string
}{
	{"aidx", "A 股主要指数"},
	{"sentiment", "市场情绪(涨跌家数 / 成交额)"},
	{"flow", "资金流向与板块榜"},
	{"rank", "个股主力资金榜"},
	{"global", "海外与港股"},
	{"commodity", "大宗商品与 A50"},
}

func (m *Model) boardEditPopover(st *boardState, anchor ui.Element) {
	ui.Popover(anchor, st.editOpen, func(panel ui.Element) {
		panel.Style(s.Width(270), s.Padding(10), s.Radius(10), s.Gap(8))
		ui.Text("显示哪些模块").Style(s.FontSize(13), s.FontWeight(s.Semibold))
		for _, mod := range boardEditMods {
			mod := mod
			on := func() bool { return boardModOn(m.PrefsSig.Get().BoardMods, mod.ID) }
			ui.ButtonBase().Label(mod.Title).OnClick(func() {
				m.UpdatePrefs(func(p *core.PrefsData) {
					p.BoardMods = toggleStringInPrefs(p.BoardMods, mod.ID, 0)
				})
			}).Style(
				s.Width(s.Fill), s.PaddingX(8), s.PaddingY(6), s.Radius(6), s.Align(s.Center), s.Gap(8),
				s.Cursor(s.CursorPointer), fadeColors, s.Hover(s.Background(colHover)),
			).Children(func() {
				ui.Text(func() string {
					if on() {
						return "✓"
					}
					return ""
				}).Style(s.Width(16), s.TextAlign(s.Center), s.TextColor(colAccent))
				ui.Text(mod.Title).Style(s.FontSize(12), s.Grow(1), s.Align(s.Start))
			})
		}
		ui.Text("A 股指数(最多 8 个)").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colT2), s.MarginTop(4))
		ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
			for _, p := range data.BoardAIndexPresets() {
				p := p
				chip(p.Name, func() bool {
					return boardModOnSlice(m.PrefsSig.Get().BoardAIdx, p.ID)
				}, func() {
					m.UpdatePrefs(func(pd *core.PrefsData) {
						pd.BoardAIdx = toggleStringInPrefs(pd.BoardAIdx, p.ID, 8)
					})
				})
			}
		})
		ui.Text("海外与港股").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colT2), s.MarginTop(4))
		ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
			for _, p := range data.BoardGlobalPresets() {
				p := p
				chip(p.Name, func() bool {
					return boardModOnSlice(m.PrefsSig.Get().BoardGlobal, p.ID)
				}, func() {
					m.UpdatePrefs(func(pd *core.PrefsData) {
						pd.BoardGlobal = toggleStringInPrefs(pd.BoardGlobal, p.ID, 0)
					})
				})
			}
		})
		ui.Text("更多选项 → 设置 → 看板 / 主窗口").Style(s.FontSize(10.5), s.TextColor(colT2), s.LineHeight(1.4))
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
}

func boardModOnSlice(list []string, id string) bool {
	return boardModOn(list, id)
}
