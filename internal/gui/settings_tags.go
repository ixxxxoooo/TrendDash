package gui

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/tags"
)

func (m *Model) secTags(ss *settingsSearch) ui.Element {
	return settingsSection(ss, "tags", "技术标签", func(sg *searchGroup) {
		sg.frm("显示技术标签", "关闭后详情页与列表都不再计算与展示标签。",
			m.prefToggle("技术标签", func(p core.PrefsData) bool { return p.TagsOn }, func(p *core.PrefsData, v bool) { p.TagsOn = v }))
		sg.frm("详情页最多显示", "在标的详情标题区展示最重要的标签条数。",
			m.prefSeg([]segOpt{{"1", "1 个"}, {"2", "2 个"}, {"3", "3 个"}, {"4", "4 个"}, {"5", "5 个"}, {"6", "6 个"}},
				func(p core.PrefsData) string {
					if p.TagShow < 1 {
						return "2"
					}
					return strconv.Itoa(p.TagShow)
				},
				func(p *core.PrefsData, v string) {
					n, _ := strconv.Atoi(v)
					if n >= 1 && n <= 6 {
						p.TagShow = n
					}
				}))
		sg.frm("列表中显示标签", "在自选列表每一行代码后显示最重要的一个标签(需开启技术标签)。",
			m.prefToggle("列表显示", func(p core.PrefsData) bool { return p.TagsInList }, func(p *core.PrefsData, v bool) { p.TagsInList = v }))
		lastGroup := ""
		for _, rule := range tags.AllRules {
			rule := rule
			if rule.Group != lastGroup {
				lastGroup = rule.Group
				sg.block(func() {
					ui.Text(rule.Group).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(colT2), s.PaddingX(14), s.PaddingTop(8))
				})
			}
			sg.frm(rule.Name, rule.Desc, m.prefToggle(rule.Name, func(p core.PrefsData) bool {
				return !slices.Contains(p.TagsOff, rule.ID)
			}, func(p *core.PrefsData, on bool) {
				if on {
					p.TagsOff = slices.DeleteFunc(p.TagsOff, func(s string) bool { return s == rule.ID })
				} else if !slices.Contains(p.TagsOff, rule.ID) {
					p.TagsOff = append(p.TagsOff, rule.ID)
				}
			}))
		}
		sg.frm(nil, "标签全部由本机用日 K 数据计算,只用于快速定位,不构成投资建议。", nil)
	})
}
