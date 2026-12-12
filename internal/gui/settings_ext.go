package gui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
)

// 设置页分区:主窗口、提醒、交易日历。对应 prototype 设置里的同名分区。

// mainShortcutList 主窗口快捷键(仅作说明展示)。
var mainShortcutList = [][2]string{
	{"⌘0 / ⌘1–9", "切换到全部 / 第 N 个分类"},
	{"⌘F 或 /", "聚焦过滤框"},
	{"⌘N / ⇧⌘N", "添加自选 / 批量添加"},
	{"⌥⌘S", "收起或展开分类栏"},
	{"↑ ↓", "在列表中切换标的"},
}

func (m *Model) secMain(ss *settingsSearch) ui.Element {
	return settingsSection(ss, "main", "主窗口", func(sg *searchGroup) {
		sg.frm("打开时先显示", "启动应用或从菜单栏打开主窗口时,先看市场看板,还是回到上次查看的标的。",
			m.prefSeg([]segOpt{{"board", "看板"}, {"", "上次的标的"}},
				func(p core.PrefsData) string { return p.HomeView },
				func(p *core.PrefsData, v string) { p.HomeView = v }))
		sg.frm("分类栏样式", "展开时的样式;窗口窄于 1000pt 时「三栏」会临时收成轨道,不改动此设置",
			m.prefSeg([]segOpt{{string(core.CatFull), "三栏"}, {string(core.CatRail), "窄轨道"}, {string(core.CatChips), "顶部胶囊"}},
				func(p core.PrefsData) string { return string(p.CatStyle) },
				func(p *core.PrefsData, v string) { p.CatStyle = core.CatStyle(v) }))
		sg.frm("收起后的样式", "点分类栏顶部的收起按钮(或 ⌥⌘S)后切换成这个样式",
			m.prefSeg([]segOpt{{string(core.CatRail), "窄轨道"}, {string(core.CatChips), "顶部胶囊"}, {string(core.CatTitle), "仅标题"}},
				func(p core.PrefsData) string { return string(p.CatCollapsedStyle) },
				func(p *core.PrefsData, v string) { p.CatCollapsedStyle = core.CatStyle(v) }))
		sg.frm("分类汇总", "分类上显示的汇总信息;涨跌家数只在「三栏」样式显示,其它样式只显示平均涨幅",
			m.prefSeg([]segOpt{{string(core.CatSummaryFull), "家数 + 平均"}, {string(core.CatSummaryAvg), "仅平均涨幅"}, {string(core.CatSummaryNone), "不显示"}},
				func(p core.PrefsData) string { return string(p.CatSummary) },
				func(p *core.PrefsData, v string) { p.CatSummary = core.CatSummary(v) }))
		sg.frm("智能分类", "涨幅榜、跌幅榜、涨停附近、最近查看、已设提醒等自动归类,不用手动维护",
			m.prefToggle("智能分类", func(p core.PrefsData) bool { return p.SmartCats }, func(p *core.PrefsData, v bool) { p.SmartCats = v }))
		sg.frm("列表排序", "「自定义」可拖拽排序;其它方式为只读排序,不会改动你的自定义顺序",
			m.prefSeg([]segOpt{{string(core.SortCustom), "自定义"}, {string(core.SortPctDesc), "涨幅 ↓"}, {string(core.SortPctAsc), "涨幅 ↑"}, {string(core.SortName), "名称"}, {string(core.SortCode), "代码"}},
				func(p core.PrefsData) string { return string(p.SortBy) },
				func(p *core.PrefsData, v string) { p.SortBy = core.SortMode(v) }))
		sg.frm("主窗口快捷键", nil, func() {
			ui.Column().Style(s.Align(s.End), s.Gap(4)).Children(func() {
				for _, k := range mainShortcutList {
					ui.Row().Style(s.Gap(6), s.Align(s.Center), s.FontSize(12), s.TextColor(colT2)).Children(func() {
						ui.Text(k[0]).Style(s.FontSize(11), s.PaddingX(6), s.Radius(5), s.Background(colChip), s.BorderWidth(.5), s.BorderColor(colSep))
						ui.Text(k[1])
					})
				}
			})
		})
	})
}

func (m *Model) secAlert(ss *settingsSearch) ui.Element {
	return settingsSection(ss, "alert", "提醒", func(sg *searchGroup) {
		sg.frm("价格提醒", "在标的详情右上角的铃铛里设置条件;触发时只发 macOS 系统通知,不在应用内弹窗。点通知会直接打开该标的。",
			m.prefToggle("价格提醒", func(p core.PrefsData) bool { return p.AlertsOn }, func(p *core.PrefsData, v bool) { p.AlertsOn = v }))
		sg.frm("休市不提醒", "非连续竞价时段不判断 A 股提醒,避免用昨日旧价误触发;期货与全球指数不受限",
			m.prefToggle("休市不提醒", func(p core.PrefsData) bool { return p.AlertQuietClosed }, func(p *core.PrefsData, v bool) { p.AlertQuietClosed = v }))
		sg.frm("通知提示音", nil,
			m.prefToggle("通知提示音", func(p core.PrefsData) bool { return p.AlertSound }, func(p *core.PrefsData, v bool) { p.AlertSound = v }))
		sg.frm("系统通知权限", func() string {
			if e := m.NotifyErr.Get(); e != "" {
				return e
			}
			return "首次发送时 macOS 会请求授权;若之前点了不允许,请到 系统设置 › 通知 中打开 TrendDash。"
		}, func() { textBtn("发送测试通知", btnOpt{small: true}, m.SendTestNotice) })
	})
}

func (m *Model) secCalendar(ss *settingsSearch) ui.Element {
	return settingsSection(ss, "cal", "交易日历", func(sg *searchGroup) {
		sg.frm("显示交易时段标记", "在详情价格旁与 Popover 底栏标出:交易中、集合竞价、午间休市、盘后、休市与节假日(期货与全球指数不标)",
			m.prefToggle("显示交易时段标记", func(p core.PrefsData) bool { return p.SessionMark }, func(p *core.PrefsData, v bool) { p.SessionMark = v }))
		sg.frm("分时集合竞价", "在分时图左侧显示 09:15–09:25 竞价区段(仅 A 股个股 / ETF)",
			m.prefToggle("显示竞价区", func(p core.PrefsData) bool { return p.KAuction }, func(p *core.PrefsData, v bool) { p.KAuction = v }))
		sg.frm("当前时段", "内置沪深交易所节假日,无需联网;休市时会提示下次开盘时间", func() {
			ui.Text(func() string { return m.currentSession().Label() }).Style(s.FontSize(12), s.TextColor(colT2), s.NoWrap(true))
		})
	})
}
