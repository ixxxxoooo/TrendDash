package gui

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

var boardModOpts = []chipOpt{
	{Value: "aidx", Title: "A 股主要指数"},
	{Value: "sentiment", Title: "市场情绪"},
	{Value: "flow", Title: "资金流向"},
	{Value: "rank", Title: "个股主力榜"},
	{Value: "global", Title: "海外与港股"},
	{Value: "commodity", Title: "大宗商品"},
}

func (m *Model) secBoard(ss *settingsSearch) ui.Element {
	return settingsSection(ss, "board", "看板", func(sg *searchGroup) {
		sg.frm("显示模块", "关掉的模块不会发请求;也可在看板右上角「自定义」里临时开关。",
			m.stringListChips(boardModOpts, func(p core.PrefsData, id string) bool {
				return hasMod(p.BoardMods, id)
			}, func(p *core.PrefsData, id string) { p.BoardMods = toggleBoardMod(p.BoardMods, id) }, 0))
		sg.frm("A 股指数", "最多 8 个,按选择顺序排列。", func() {
			m.boardPresetChips(data.BoardAIndexPresets(), func(p core.PrefsData) []string { return p.BoardAIdx },
				func(p *core.PrefsData, id string) { togglePrefsString(p, &p.BoardAIdx, id, 8) })()
		})
		sg.frm("海外与港股", "按分组选择;数据来自腾讯与新浪。", func() {
			m.boardPresetChipsGrouped(data.BoardGlobalPresets(), func(p core.PrefsData) []string { return p.BoardGlobal },
				func(p *core.PrefsData, id string) { togglePrefsString(p, &p.BoardGlobal, id, 0) })()
		})
		sg.frm("看板刷新", "看板可见时才请求:指数随主刷新;情绪与资金榜按此间隔合并请求。",
			m.prefSeg([]segOpt{{"30", "30 秒"}, {"60", "60 秒"}, {"120", "2 分钟"}},
				func(p core.PrefsData) string { return strconv.Itoa(p.BoardRefresh) },
				func(p *core.PrefsData, v string) { p.BoardRefresh, _ = strconv.Atoi(v) }))
		sg.frm("休市后", "保留最后一次数据,下一交易日开盘前自动恢复。", func() {
			ui.Text("自动").Style(s.FontSize(12), s.TextColor(colT2))
		})
	})
}

func (m *Model) boardPresetChips(presets []data.BoardPreset, pick func(core.PrefsData) []string, toggle func(*core.PrefsData, string)) func() {
	opts := make([]chipOpt, 0, len(presets))
	for _, p := range presets {
		opts = append(opts, chipOpt{Value: p.ID, Title: p.Name})
	}
	return m.stringListChips(opts, func(pd core.PrefsData, id string) bool {
		for _, x := range pick(pd) {
			if x == id {
				return true
			}
		}
		return false
	}, toggle, 0)
}

func (m *Model) boardPresetChipsGrouped(presets []data.BoardPreset, pick func(core.PrefsData) []string, toggle func(*core.PrefsData, string)) func() {
	return func() {
		ui.Column().Style(s.Gap(8), s.Align(s.End), s.MaxWidth(420)).Children(func() {
			last := ""
			for _, p := range presets {
				if p.Group != last {
					last = p.Group
					ui.Text(p.Group).Style(s.Width(s.Fill), s.FontSize(10.5), s.TextColor(colT2), s.TextAlign(s.End), s.MarginTop(4))
				}
				p := p
				chip(p.Name, func() bool {
					for _, x := range pick(m.PrefsSig.Get()) {
						if x == p.ID {
							return true
						}
					}
					return false
				}, func() {
					m.UpdatePrefs(func(pd *core.PrefsData) { toggle(pd, p.ID) })
				})
			}
		})
	}
}
