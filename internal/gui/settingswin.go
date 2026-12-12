package gui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// settingsWindow 设置占满整个主窗口(占位:先沿用旧的设置页,由后续任务替换为「左侧导航 + 右侧内容」)。
func (m *Model) settingsWindow(c *ui.Context) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(colWin)).Children(func() {
		ui.ScrollView().Style(s.Grow(1), s.Basis(0), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.PaddingX(24), s.PaddingTop(40), s.PaddingBottom(24)).Children(func() { m.settingsView(c) })
		})
	})
}
