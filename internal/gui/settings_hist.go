package gui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
)

func (m *Model) secHist(c *ui.Context, ss *settingsSearch) ui.Element {
	clearOpen := ui.NewSignal(false)
	return settingsSection(ss, "hist", "历史数据", func(sg *searchGroup) {
		sg.frm("新加入标的时自动补全", "首次打开一个标的会一次性拉取全部历史并保存在本机,之后只增量更新。",
			m.prefToggle("自动补全历史", func(p core.PrefsData) bool { return p.HistAuto }, func(p *core.PrefsData, v bool) { p.HistAuto = v }))
		sg.frm("已缓存", nil, func() {
			ui.Text(func() string {
				if m.svc == nil || m.svc.History == nil {
					return "—"
				}
				n, b := m.svc.History.Stats()
				return fmt.Sprintf("%d 个标的 · %s", n, sizeText(b))
			}).Style(s.FontSize(12), s.TextColor(colT2), tnum)
		})
		sg.frm("清除全部本地历史", "清除后下次打开标的会重新拉取并保存。", func() {
			textBtn("清除…", btnOpt{kind: btnDanger, small: true}, func() { clearOpen.Set(true) })
		})
		sg.frm(nil, "日 / 周 / 月 K 线保存在应用支持目录;分钟 K 仅展示数据源提供的最近约 600 根,不做本地累积。", nil)
		ui.AlertDialog(clearOpen,
			func() string { return "清除全部本地历史?" },
			"将删除本机已缓存的全部日 / 周 / 月 K 线,下次打开标的时会重新补全。此操作无法撤销。",
			ui.AlertButton{Label: "取消"},
			ui.AlertButton{Label: "清除", Destructive: true, OnClick: func() {
				if m.svc != nil && m.svc.History != nil {
					if err := m.svc.History.ClearAll(); err != nil {
						c.Toast("清除失败:" + err.Error())
						return
					}
				}
				c.Toast("已清除本地历史缓存")
			}},
		)
	})
}
