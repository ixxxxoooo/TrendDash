package gui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// boardView 市场看板主区域(默认首页)。
func (m *Model) boardView(c *ui.Context) {
	st := newBoardState()
	m.boardStartPoll(c, st)
	m.Sched.RefreshOnDemand()
	m.Sched.Reschedule()

	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(1000), s.AlignSelf(s.Center)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(8), s.MarginBottom(12)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Align(s.Start)).Children(func() {
				ui.Text("市场看板").Style(s.FontSize(22), s.FontWeight(s.Bold))
				ui.Row().Style(s.Gap(8), s.Align(s.Center), s.FontSize(11.5), s.TextColor(colT2), s.MarginTop(4)).Children(func() {
					ui.Text(func() string { return m.boardAShareSession() })
					ui.Text(func() string {
						t := st.updatedAt.Get()
						if t.IsZero() {
							return "数据更新于 --"
						}
						return fmt.Sprintf("数据更新于 %s", fmtBoardTime(t))
					}).Style(tnum)
					ui.Text("· 腾讯 / 新浪")
				})
			})
			textBtn("刷新", btnOpt{small: true, kind: btnPlain}, func() {
				st.retry.Update(func(n int) int { return n + 1 })
			})
			editBtn := textBtn("编辑看板", btnOpt{small: true, kind: btnPrimary}, func() {
				st.editOpen.Update(func(b bool) bool { return !b })
			})
			m.boardEditPopover(st, editBtn)
		})

		ui.Dynamic(func() {
			m.PrefsSig.Get()
			m.UpColor.Get() // 红涨绿跌切换时重绘
			m.DownColor.Get()
			st.snap.Get()
			st.busy.Get()
			st.sectorTab.Get()
			st.flowTab.Get()
			st.stockTab.Get()
			st.globalTab.Get()
			st.rankHideETF.Get()
			mods := m.PrefsSig.Get().BoardMods
			for _, id := range boardModOrder {
				if !boardModOn(mods, id) {
					continue
				}
				switch id {
				case "aidx":
					m.boardModAIdx(st)
				case "sentiment":
					m.boardModSentiment(st)
				case "flow":
					ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(12), s.MarginBottom(0)).Children(func() {
						ui.Column().Style(s.Grow(1), s.Basis(330), s.MinWidth(330)).Children(func() {
							m.boardModFlow(st)
						})
						ui.Column().Style(s.Grow(1), s.Basis(330), s.MinWidth(330)).Children(func() {
							m.boardModSector(st)
						})
					})
				case "rank":
					m.boardModRank(st)
				case "global":
					m.boardModGlobal(st)
				case "commodity":
					m.boardModCommodity(st)
				}
			}
		})

		ui.Text("资金流向按成交额划分单子大小,各家口径不同,与券商 / 其它软件的数字不会完全一致;数据来自公开接口,仅供个人参考,不构成投资建议。看板不可见或窗口关闭时不发请求。").
			Style(s.FontSize(11), s.TextColor(colT2), s.LineHeight(1.6), s.Padding(4))
	})
}
