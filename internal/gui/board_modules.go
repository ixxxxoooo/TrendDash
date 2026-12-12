package gui

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/market"
)

// boardCard 看板模块卡片外壳。
func boardCard(title, sub string, right func(), body func()) {
	ui.Column().Style(
		s.Width(s.Fill), s.Background(colCard), s.Radius(12), s.PaddingX(14), s.PaddingTop(12), s.PaddingBottom(14),
		s.Gap(10), s.MinWidth(0), s.MarginBottom(12),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.MinHeight(22)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold))
			if sub != "" {
				ui.Text(sub).Style(s.FontSize(11), s.TextColor(colT2))
			}
			ui.Spacer()
			if right != nil {
				right()
			}
		})
		body()
	})
}

func boardModuleFail(msg string, retry func()) {
	ui.Column().Style(s.Gap(8), s.PaddingY(12)).Children(func() {
		ui.Text(msg).Style(s.FontSize(12), s.TextColor(colWarn))
		textBtn("重试", btnOpt{small: true}, retry)
	})
}

func boardModuleLoading() {
	ui.Text("加载中…").Style(s.FontSize(12), s.TextColor(colT2), s.PaddingY(16))
}

func (m *Model) boardModAIdx(st *boardState) {
	if !boardModOn(m.PrefsSig.Get().BoardMods, "aidx") {
		return
	}
	ids := m.PrefsSig.Get().BoardAIdx
	boardCard("A 股主要指数", "腾讯 · 一次请求取全部", func() {
		ui.Text(func() string { return m.boardAShareSession() }).Style(s.FontSize(11), s.TextColor(colT2))
	}, func() {
		if len(ids) == 0 {
			ui.Text("未选择指数,可在「编辑看板」或设置里勾选").Style(s.FontSize(12), s.TextColor(colT2))
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
			for _, full := range ids {
				full := full
				m.boardIdxCard(full, false, "")
			}
		})
		for _, full := range ids {
			m.LoadSpark(full)
		}
	})
}

func (m *Model) boardIdxCard(full string, mini bool, note string) {
	name := boardPresetName(full)
	q := m.Quote(full)
	click := func() {
		m.pickSymbol(full)
		m.View.Set(ViewList)
	}
	ui.ButtonBase().Label(name).OnClick(click).Style(
		s.MinWidth(136), s.MaxWidth(220), s.Grow(1), s.Basis(150), s.Padding(10), s.Radius(10),
		s.Background(colWin), s.Align(s.Start), s.Gap(4), s.Cursor(s.CursorPointer),
		fadeColors, s.Hover(s.Background(colHover)),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(4), s.Align(s.Start)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(name).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.Grow(1))
				if sym, ok := data.ParseSymbol(full); ok {
					ui.Text(sym.DisplayCode()).Style(s.FontSize(10), s.TextColor(colT2), tnum)
				}
			})
			ui.Text(m.quoteText(q, fPrice)).Style(s.FontSize(18), s.FontWeight(s.Bold), tnum, s.TextColor(m.quoteColor(q, fPrice)))
			ui.Row().Style(s.Gap(6)).Children(func() {
				ui.Text(m.quoteText(q, fChg)).Style(s.FontSize(11), tnum, s.TextColor(m.quoteColor(q, fChg)))
				ui.Text(m.quoteText(q, fPct)).Style(s.FontSize(11), tnum, s.TextColor(m.quoteColor(q, fPct)))
			})
			if !mini {
				ui.Box().Style(s.Width(s.Fill), s.Height(24)).Children(func() {
					sp := m.Spark(full)
					ui.Show(func() bool {
						sv := sp.Get()
						return sv.Series != nil && len(sv.Series.Bars) > 1
					}, func() {
						m.sparkline(full, 24, 1, true, true, s.Width(s.Fill))
					}, func() {
						m.boardSparkFallback(q)
					})
				})
			}
			if note != "" {
				ui.Text(note).Style(s.FontSize(10), s.TextColor(colT2))
			}
		})
	})
}

func (m *Model) boardSparkFallback(q interface{ Get() QuoteVM }) {
	ui.Box().Style(s.Width(s.Fill), s.Height(8), s.Radius(4), s.Background(colChip)).Children(func() {
		ui.Box().Style(
			s.Height(s.Fill),
			s.Width(func() s.Length {
				vm := q.Get()
				if !vm.OK {
					return s.Percent(0)
				}
				w := math.Min(100, math.Abs(vm.Q.ChangePercent())) / 100 * 100
				if w < 8 {
					w = 8
				}
				return s.Percent(float32(w))
			}),
			s.Background(func() s.Color { return m.trendColor(q.Get().trend(fPct)) }),
			s.Radius(4),
		)
	})
}

func (m *Model) boardModSentiment(st *boardState) {
	if !boardModOn(m.PrefsSig.Get().BoardMods, "sentiment") {
		return
	}
	snap := st.snap.Get()
	br := snap.Breadth
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(12), s.MarginBottom(12)).Children(func() {
		boardCard("市场情绪", fmt.Sprintf("沪深京 %d 只 · 新浪全市场榜单统计", br.Value.Total), nil, func() {
			if br.Err != nil && br.Value.Total == 0 {
				boardModuleFail("加载失败:"+br.Err.Error(), func() { st.retry.Update(func(n int) int { return n + 1 }) })
				return
			}
			if br.Value.Total == 0 && st.busy.Peek() {
				boardModuleLoading()
				return
			}
			b := br.Value
			sub := ""
			if m.Clock.Phase(m.now()) != core.PhaseTrading && !br.UpdatedAt.IsZero() {
				sub = "收盘数据 · " + fmtBoardTime(br.UpdatedAt)
			}
			ui.Show(func() bool { return sub != "" }, func() {
				ui.Text(sub).Style(s.FontSize(10.5), s.TextColor(colT2), s.MarginBottom(4))
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.MarginBottom(8)).Children(func() {
				ui.Column().Style(s.Gap(1)).Children(func() {
					ui.Text(fmt.Sprint(b.Up)).Style(s.FontSize(26), s.FontWeight(s.Bold), tnum, s.TextColor(m.UpColor.Peek()))
					ui.Text("上涨").Style(s.FontSize(11), s.TextColor(colT2))
				})
				ui.Column().Style(s.Gap(1), s.Align(s.Center)).Children(func() {
					ui.Text(fmt.Sprint(b.Flat)).Style(s.FontSize(18), tnum, s.TextColor(colT2))
					ui.Text("平盘").Style(s.FontSize(11), s.TextColor(colT2))
				})
				ui.Column().Style(s.Gap(1), s.Align(s.End)).Children(func() {
					ui.Text(fmt.Sprint(b.Down)).Style(s.FontSize(26), s.FontWeight(s.Bold), tnum, s.TextColor(m.DownColor.Peek()))
					ui.Text("下跌").Style(s.FontSize(11), s.TextColor(colT2))
				})
			})
			ratioBar(m, b.Up, b.Flat, b.Down, 8)
			ui.Row().Style(s.Gap(16), s.FontSize(12), s.MarginTop(8), s.Align(s.Center)).Children(func() {
				ui.Text(fmt.Sprintf("涨停 %d", b.LimitUp)).Style(tnum, s.TextColor(m.UpColor.Peek()))
				ui.Text(fmt.Sprintf("跌停 %d", b.LimitDown)).Style(tnum, s.TextColor(m.DownColor.Peek()))
				if b.Down > 0 {
					ui.Spacer()
					ui.Text(fmt.Sprintf("涨 : 跌 = %.2f : 1", float64(b.Up)/float64(b.Down))).Style(s.FontSize(11), s.TextColor(colT3))
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.MarginTop(8), s.Gap(3)).Children(func() {
				histBar(m, b)
			})
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(3), s.MarginTop(4)).Children(func() {
				for i, lab := range market.HistBinLabels {
					i, lab := i, lab
					ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center)).Children(func() {
						ui.Text(func() string { return fmt.Sprint(b.Histogram[i]) }).Style(s.FontSize(9), tnum, s.TextColor(colT2))
						ui.Text(lab).Style(s.FontSize(8), s.TextColor(colT3), s.TextAlign(s.Center))
					})
				}
			})
		})
		boardCard("成交与板块广度", "腾讯指数成交额 + 新浪分板块", nil, func() {
			if br.Err != nil && br.Value.Total == 0 {
				boardModuleFail("加载失败", func() { st.retry.Update(func(n int) int { return n + 1 }) })
				return
			}
			b := br.Value
			amt := sumBoardAmount(b)
			ui.Column().Style(s.Gap(2), s.MarginBottom(10)).Children(func() {
				ui.Text("两市成交额").Style(s.FontSize(11), s.TextColor(colT2))
				ui.Text(fmtYi(amt, false)).Style(s.FontSize(24), s.FontWeight(s.Bold), tnum)
			})
			ui.Row().Style(s.FontSize(10.5), s.TextColor(colT3), s.PaddingBottom(4), s.Gap(8)).Children(func() {
				ui.Text("板块").Style(s.Width(62))
				ui.Text("涨 / 跌").Style(s.Grow(1))
				ui.Text("成交额").Style(s.Width(64), s.TextAlign(s.End))
			})
			hairline()
			for _, bs := range b.Boards {
				bs := bs
				ui.Row().Style(s.Height(26), s.Gap(8), s.Align(s.Center), s.FontSize(11.5)).Children(func() {
					ui.Text(bs.Kind.Title()).Style(s.Width(62), s.SingleLine(true))
					ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(40)).Children(func() {
						ratioBar(m, bs.Up, bs.Flat, bs.Down, 6)
					})
					ui.Text(fmt.Sprintf("%d/%d", bs.Up, bs.Down)).Style(s.Width(78), s.TextAlign(s.End), tnum,
						s.TextColor(colT1))
					ui.Text(fmtYi(bs.Amount, false)).Style(s.Width(64), s.TextAlign(s.End), tnum, s.TextColor(colT2))
				})
			}
		})
	})
}

func (m *Model) boardModFlow(st *boardState) {
	if !boardModOn(m.PrefsSig.Peek().BoardMods, "flow") {
		return
	}
	snap := st.snap.Peek()
	mf := snap.MarketFlow
	boardCard("资金流向 · 全市场", "主力 = 超大单 + 大单(新浪口径)", nil, func() {
		if mf.Err != nil && mf.Value.MainNet == 0 && mf.Value.LimitNote == "" {
			boardModuleFail("加载失败:"+mf.Err.Error(), func() { st.retry.Update(func(n int) int { return n + 1 }) })
			return
		}
		if mf.Value.MainNet == 0 && mf.Err == nil && st.busy.Peek() {
			boardModuleLoading()
			return
		}
		f := mf.Value
		main := f.MainNet
		ui.Row().Style(s.Gap(16), s.Align(s.Center), s.MarginBottom(8)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				lab := "今日主力净流入"
				if main < 0 {
					lab = "今日主力净流出"
				}
				ui.Text(lab).Style(s.FontSize(11), s.TextColor(colT2))
				col := m.UpColor
				if main < 0 {
					col = m.DownColor
				}
				ui.Text(fmtYi(main, true)).Style(s.FontSize(22), s.FontWeight(s.Bold), tnum, s.TextColor(func() s.Color { return col.Get() }))
			})
			ui.Text("≈ 各行业主力净额合计").Style(s.FontSize(11), s.TextColor(colT2))
		})
		tiers := f.Tiers
		mx := math.Max(math.Max(math.Abs(tiers.ExtraLarge), math.Abs(tiers.Large)), math.Max(math.Abs(tiers.Medium), math.Abs(tiers.Small)))
		if mx == 0 && f.LimitNote != "" {
			ui.Text("接口暂不提供分档数据").Style(s.FontSize(11.5), s.TextColor(colT2), s.PaddingY(8))
		} else if mx > 0 {
			for _, pair := range [][2]any{{"超大单", tiers.ExtraLarge}, {"大单", tiers.Large}, {"中单", tiers.Medium}, {"小单", tiers.Small}} {
				name, val := pair[0].(string), pair[1].(float64)
				ui.Row().Style(s.Gap(8), s.Align(s.Center), s.MarginBottom(4)).Children(func() {
					ui.Text(name).Style(s.Width(44), s.FontSize(11.5))
					dvBar(m, val, mx, 8)
					col := m.UpColor
					if val < 0 {
						col = m.DownColor
					}
					ui.Text(fmtYi(val, true)).Style(s.Width(72), s.TextAlign(s.End), tnum, s.FontSize(11.5),
						s.TextColor(func() s.Color { return col.Get() }))
				})
			}
		}
		if len(f.MainSeries5) == 0 {
			ui.Text("接口暂不提供近 5 日全市场主力序列").Style(s.FontSize(11), s.TextColor(colT2), s.MarginTop(8))
		}
	})
}

func (m *Model) boardModSector(st *boardState) {
	if !boardModOn(m.PrefsSig.Peek().BoardMods, "flow") {
		return
	}
	snap := st.snap.Peek()
	tab := st.sectorTab.Peek()
	dir := st.flowTab.Peek()
	var slot market.ModuleResult[market.SectorFlows]
	switch {
	case tab == "con" && dir == "out":
		slot = snap.SectorConOut
	case tab == "con":
		slot = snap.SectorConIn
	case dir == "out":
		slot = snap.SectorIndOut
	default:
		slot = snap.SectorIndIn
	}
	boardCard("板块资金榜", "新浪 · 近 1 个交易日", func() {
		ui.Row().Style(s.Gap(6)).Children(func() {
			segmentedPad([]segOpt{{"ind", "行业"}, {"con", "概念"}}, st.sectorTab.Get, st.sectorTab.Set, 10)
			segmentedPad([]segOpt{{"in", "净流入"}, {"out", "净流出"}}, st.flowTab.Get, st.flowTab.Set, 8)
		})
	}, func() {
		if slot.Err != nil && len(slot.Value.Rows) == 0 {
			boardModuleFail("加载失败:"+slot.Err.Error(), func() { st.retry.Update(func(n int) int { return n + 1 }) })
			return
		}
		if len(slot.Value.Rows) == 0 && st.busy.Peek() {
			boardModuleLoading()
			return
		}
		m.boardFlowRows(slot.Value.Rows)
	})
}

func (m *Model) boardFlowRows(rows []market.SectorFlowRow) {
	if len(rows) == 0 {
		ui.Text("暂无数据").Style(s.FontSize(12), s.TextColor(colT2))
		return
	}
	mx := 0.01
	for _, r := range rows {
		mx = math.Max(mx, math.Abs(r.MainNet))
	}
	ui.Row().Style(s.FontSize(10.5), s.TextColor(colT3), s.PaddingBottom(4), s.Gap(6)).Children(func() {
		ui.Text("#").Style(s.Width(18))
		ui.Text("板块").Style(s.Grow(1))
		ui.Text("涨跌幅").Style(s.Width(52))
		ui.Text("主力净额").Style(s.Width(72), s.TextAlign(s.End))
	})
	for i, r := range rows {
		i, r := i, r
		ui.Row().Style(s.Gap(6), s.Align(s.Center), s.MinHeight(26), s.FontSize(11.5)).Children(func() {
			ui.Text(fmt.Sprint(i+1)).Style(s.Width(18), tnum, s.TextColor(colT2))
			ui.Text(r.Name).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true))
			pct := r.ChangePct * 100
			col := m.UpColor
			if pct < 0 {
				col = m.DownColor
			}
			ui.Text(fmtPercent(pct)).Style(s.Width(52), tnum, s.TextColor(func() s.Color { return col.Get() }))
			rankBar(m, r.MainNet, mx, 8)
			c2 := m.UpColor
			if r.MainNet < 0 {
				c2 = m.DownColor
			}
			ui.Text(fmtYi(r.MainNet, true)).Style(s.Width(72), s.TextAlign(s.End), tnum, s.TextColor(func() s.Color { return c2.Get() }))
		})
	}
}

func (m *Model) boardModRank(st *boardState) {
	if !boardModOn(m.PrefsSig.Get().BoardMods, "rank") {
		return
	}
	snap := st.snap.Get()
	dir := st.stockTab.Get()
	slot := snap.StockIn
	if dir == "out" {
		slot = snap.StockOut
	}
	boardCard("个股主力资金榜", "新浪 · 已剔除 ETF", func() {
		ui.Row().Style(s.Gap(6)).Children(func() {
			segmentedPad([]segOpt{{"in", "净流入"}, {"out", "净流出"}}, st.stockTab.Get, st.stockTab.Set, 8)
			chip("隐藏 ETF", func() bool { return st.rankHideETF.Get() }, func() { st.rankHideETF.Update(func(b bool) bool { return !b }) })
		})
	}, func() {
		if slot.Err != nil && len(slot.Value.Rows) == 0 {
			boardModuleFail("加载失败:"+slot.Err.Error(), func() { st.retry.Update(func(n int) int { return n + 1 }) })
			return
		}
		if len(slot.Value.Rows) == 0 && st.busy.Peek() {
			boardModuleLoading()
			return
		}
		rows := slot.Value.Rows
		if st.rankHideETF.Peek() {
			var f []market.StockFlowRankRow
			for _, r := range rows {
				if !market.IsETFForRank(r.Symbol) {
					f = append(f, r)
				}
			}
			rows = f
		}
		m.boardStockRows(rows)
	})
}

func (m *Model) boardStockRows(rows []market.StockFlowRankRow) {
	if len(rows) == 0 {
		ui.Text("暂无数据").Style(s.FontSize(12), s.TextColor(colT2))
		return
	}
	mx := 0.01
	for _, r := range rows {
		mx = math.Max(mx, math.Abs(r.MainNet))
	}
	for i, r := range rows {
		i, r := i, r
		full := r.Symbol.Full()
		ui.ButtonBase().Label(r.Name).OnClick(func() {
			m.pickSymbol(full)
			m.View.Set(ViewList)
		}).Style(
			s.Width(s.Fill), s.Gap(6), s.Align(s.Center), s.MinHeight(28), s.Cursor(s.CursorPointer),
			fadeColors, s.Hover(s.Background(colHover)), s.Radius(6),
		).Children(func() {
			ui.Text(fmt.Sprint(i+1)).Style(s.Width(18), tnum, s.TextColor(colT2))
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Start)).Children(func() {
				ui.Text(r.Name).Style(s.SingleLine(true))
				ui.Text(r.Symbol.DisplayCode()).Style(s.FontSize(10), s.TextColor(colT2), tnum)
			})
			pct := r.ChangePct * 100
			col := m.UpColor
			if pct < 0 {
				col = m.DownColor
			}
			ui.Text(fmtPercent(pct)).Style(s.Width(56), tnum, s.TextColor(func() s.Color { return col.Get() }))
			rankBar(m, r.MainNet, mx, 8)
			c2 := m.UpColor
			if r.MainNet < 0 {
				c2 = m.DownColor
			}
			ui.Text(fmtYi(r.MainNet, true)).Style(s.Width(72), s.TextAlign(s.End), tnum, s.TextColor(func() s.Color { return c2.Get() }))
		})
	}
}

func (m *Model) boardModGlobal(st *boardState) {
	if !boardModOn(m.PrefsSig.Get().BoardMods, "global") {
		return
	}
	pick := m.PrefsSig.Get().BoardGlobal
	tab := st.globalTab.Get()
	boardCard("海外与港股", "新浪 · 腾讯 · 按各市场开收盘自动降频", func() {
		segmentedPad([]segOpt{
			{"all", "全部"}, {"港股", "港股"}, {"美股", "美股"}, {"日韩", "日韩"}, {"欧洲", "欧洲"}, {"其他亚太", "其他"},
		}, st.globalTab.Get, func(v string) {
			if v == "其他" {
				st.globalTab.Set("其他亚太")
			} else {
				st.globalTab.Set(v)
			}
		}, 8)
	}, func() {
		any := false
		for _, grp := range globalGroupOrder {
			if tab != "all" && tab != grp && !(tab == "其他亚太" && grp == "其他亚太") {
				continue
			}
			var ids []string
			for _, id := range pick {
				if p, ok := boardGlobalByID[id]; ok && p.Group == grp {
					ids = append(ids, id)
				}
			}
			if len(ids) == 0 {
				continue
			}
			any = true
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.MarginTop(8), s.MarginBottom(6)).Children(func() {
				ui.Text(grp).Style(s.FontSize(12), s.FontWeight(s.Semibold))
				ui.Text(m.boardGlobalStatus(grp)).Style(s.FontSize(11), s.TextColor(colT2))
			})
			ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
				for _, id := range ids {
					note := ""
					if sym, ok := data.ParseSymbol(id); ok {
						note = sym.MarketTag()
					}
					m.boardIdxCard(id, true, note)
				}
			})
		}
		if !any {
			ui.Text("没有选中的指数,到设置 → 看板里勾选").Style(s.FontSize(12), s.TextColor(colT2), s.PaddingY(12))
		}
	})
}

func (m *Model) boardGlobalStatus(group string) string {
	if m.Clock.FuturesMayBeOpen(m.now()) {
		return "交易中"
	}
	return "已收盘"
}

func (m *Model) boardModCommodity(st *boardState) {
	if !boardModOn(m.PrefsSig.Get().BoardMods, "commodity") {
		return
	}
	boardCard("大宗商品与 A50", "新浪", nil, func() {
		groups := map[string][]data.BoardPreset{}
		for _, p := range boardCommodity {
			groups[p.Group] = append(groups[p.Group], p)
		}
		order := []string{"贵金属", "能源", "有色", "国内主力", "A50"}
		for _, g := range order {
			list := groups[g]
			if len(list) == 0 {
				continue
			}
			ui.Text(g).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.MarginTop(8), s.MarginBottom(6))
			ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
				for _, p := range list {
					m.boardIdxCard(p.ID, true, p.Group)
				}
			})
		}
	})
}
