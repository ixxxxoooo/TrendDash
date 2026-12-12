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

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(8), s.MarginBottom(12)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Start)).Children(func() {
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
			m.UpColor.Get()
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
				if id == "commodity" {
					continue
				}
				if !boardModOn(mods, id) && id != "rank" {
					continue
				}
				switch id {
				case "aidx":
					if boardModOn(mods, "aidx") {
						m.boardModAIdx(st)
					}
				case "sentiment":
					if boardModOn(mods, "sentiment") {
						m.boardModSentiment(st)
					}
				case "flow":
					if boardModOn(mods, "flow") {
						boardGrid2(func() { m.boardModFlow(st) }, func() { m.boardModSector(st) })
					}
				case "rank":
					m.boardRowRankCommodity(st, mods)
				case "global":
					if boardModOn(mods, "global") {
						m.boardModGlobal(st)
					}
				}
			}
		})

		ui.Text("资金流向按成交额划分单子大小,各家口径不同,与券商 / 其它软件的数字不会完全一致;数据来自公开接口,仅供个人参考,不构成投资建议。看板不可见或窗口关闭时不发请求。").
			Style(s.FontSize(11), s.TextColor(colT2), s.LineHeight(1.6), s.Padding(4))
	})
}

func (m *Model) boardRowRankCommodity(st *boardState, mods []string) {
	rank := boardModOn(mods, "rank")
	comm := boardModOn(mods, "commodity")
	if !rank && !comm {
		return
	}
	if rank && comm {
		boardGrid2(func() { m.boardModRank(st) }, func() { m.boardModCommodity(st) })
		return
	}
	if rank {
		m.boardModRank(st)
	} else {
		m.boardModCommodity(st)
	}
}

// boardGrid2 两列等高并排。
func boardGrid2(left, right func()) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch), s.MarginBottom(12), s.NoShrink(true)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(left)
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(right)
	})
}
