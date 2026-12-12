package gui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// searchGroup 带搜索过滤的分组卡片构建器。
type searchGroup struct {
	g         *group
	ss        *settingsSearch
	secTitle  string
	rowChecks []func() bool
}

func newSearchGroup(ss *settingsSearch, secTitle string) *searchGroup {
	return &searchGroup{g: &group{}, ss: ss, secTitle: secTitle}
}

func (sg *searchGroup) frm(label, desc any, ctrl func()) {
	sg.rowChecks = append(sg.rowChecks, sg.ss.rowMatch(sg.secTitle, label, desc))
	ui.Show(sg.ss.rowMatch(sg.secTitle, label, desc), func() {
		sg.g.frm(label, desc, ctrl)
	})
}

func (sg *searchGroup) frmWhen(cond func() bool, label, desc any, ctrl func()) {
	sg.rowChecks = append(sg.rowChecks, func() bool {
		if cond != nil && !cond() {
			return false
		}
		return sg.ss.matchParts(sg.secTitle, anyString(label), anyString(desc))
	})
	ui.Show(func() bool {
		if cond != nil && !cond() {
			return false
		}
		return sg.ss.matchParts(sg.secTitle, anyString(label), anyString(desc))
	}, func() {
		sg.g.frmWhen(cond, label, desc, ctrl)
	})
}

func (sg *searchGroup) block(fn func()) {
	sg.rowChecks = append(sg.rowChecks, func() bool { return sg.ss.matchParts(sg.secTitle, sg.secTitle) })
	ui.Show(func() bool { return sg.ss.matchParts(sg.secTitle, sg.secTitle) }, func() {
		sg.g.block(fn)
	})
}

func (sg *searchGroup) optional(cond func() bool, fn func()) {
	sg.rowChecks = append(sg.rowChecks, func() bool {
		if cond != nil && !cond() {
			return false
		}
		return sg.ss.query() == "" || sg.ss.matchParts(sg.secTitle, sg.secTitle)
	})
	ui.Show(func() bool {
		if cond != nil && !cond() {
			return false
		}
		return sg.ss.query() == "" || sg.ss.matchParts(sg.secTitle, sg.secTitle)
	}, func() {
		sg.g.optional(cond, fn)
	})
}

func (sg *searchGroup) secVisible() func() bool {
	return sg.ss.secMatch(sg.secTitle, sg.rowChecks...)
}

// settingsSection 一个可滚动定位的设置分区(稳定 id)。
func settingsSection(ss *settingsSearch, id, title string, build func(sg *searchGroup)) ui.Element {
	sg := newSearchGroup(ss, title)
	return ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(sg.secVisible(), func() {
			ui.Column().Style(s.Width(s.Fill), s.MarginTop(20)).Children(func() {
				ui.Text(title).Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(colT1), s.MarginLeft(2), s.MarginBottom(10))
				ui.Column().Style(s.Width(s.Fill), s.Background(colCard), s.Radius(12), s.Overflow(s.Clip)).Children(func() {
					build(sg)
				})
			})
		})
	})
}
