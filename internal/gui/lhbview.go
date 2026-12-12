package gui

import (
	"context"
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"math"

	"github.com/ixxxxoooo/TrendDash/internal/lhb"
)

type lhbViewState struct {
	tab        *ui.Signal[string]
	date       *ui.Signal[string]
	sel        *ui.Signal[string]
	rev        *ui.Signal[int]
	loading    *ui.Signal[bool]
	failed     *ui.Signal[bool]
	detLoading *ui.Signal[bool]
	detFailed  *ui.Signal[bool]
	gen        uint64
	dates      []string
	entries    []lhb.Entry
	detail     *lhb.Entry
}

func (m *Model) newLHBViewState() *lhbViewState {
	return &lhbViewState{
		tab:        ui.NewSignal("all"),
		date:       ui.NewSignal(""),
		sel:        ui.NewSignal(""),
		rev:        ui.NewSignal(0),
		loading:    ui.NewSignal(true),
		failed:     ui.NewSignal(false),
		detLoading: ui.NewSignal(false),
		detFailed:  ui.NewSignal(false),
	}
}

func (m *Model) lhbView(c *ui.Context) {
	st := m.newLHBViewState()
	ctx := context.Background()

	// 首次进入:拉取可选日期并加载最近一个交易日(只做一次)。
	func() {
		st.gen++
		g := st.gen
		go func() {
			dates, err := m.svc.LHB.Dates(ctx)
			if g != st.gen {
				return
			}
			m.post(func() {
				if err != nil {
					st.loading.Set(false)
					st.failed.Set(true)
					return
				}
				st.dates = dates
				if st.date.Peek() == "" && len(dates) > 0 {
					st.date.Set(dates[0])
				}
				st.loading.Set(false)
				st.rev.Update(func(n int) int { return n + 1 })
			})
		}()
	}()

	ui.Watch(st.date.Get, func(date string, _ string) {
		if date == "" {
			return
		}
		st.gen++
		g := st.gen
		st.loading.Set(true)
		st.failed.Set(false)
		st.entries = nil
		st.sel.Set("")
		st.detail = nil
		go func() {
			day, err := m.svc.LHB.Day(ctx, date)
			if g != st.gen {
				return
			}
			m.post(func() {
				st.loading.Set(false)
				if err != nil {
					st.failed.Set(true)
					return
				}
				st.entries = day.Entries
				st.rev.Update(func(n int) int { return n + 1 })
				if len(day.Entries) > 0 {
					key := lhbEntryKey(day.Entries[0])
					st.sel.Set(key)
					m.loadLHBDetail(ctx, st, g, day.Entries[0])
				}
			})
		}()
	})

	ui.Watch(st.sel.Get, func(key string, _ string) {
		if key == "" {
			st.detail = nil
			st.rev.Update(func(n int) int { return n + 1 })
			return
		}
		ent := m.lhbFindEntry(st, key)
		if ent == nil {
			return
		}
		st.gen++
		g := st.gen
		m.loadLHBDetail(ctx, st, g, *ent)
	})

	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		m.lhbHead()
		m.lhbBar(c, st)
		ui.Dynamic(func() {
			st.rev.Get()
			m.UpColor.Get() // 红涨绿跌切换时重绘
			m.DownColor.Get()
			_ = st.tab.Get()
			_ = st.loading.Get()
			if st.loading.Get() {
				m.lhbSkeleton()
				return
			}
			if st.failed.Get() {
				m.lhbEmpty("加载失败", func() {
					d := st.date.Get()
					st.date.Set("")
					st.date.Set(d)
				})
				return
			}
			m.lhbBody(c, st)
		})
		ui.Text("龙虎榜是交易所公开信息,仅在触发异常波动条件的个股上榜,不代表买卖建议。数据来自新浪,席位以交易所披露为准。").Style(
			s.MarginTop(14), s.FontSize(11), s.TextColor(colT2), s.LineHeight(1.45))
	})
}

// 龙虎榜表格的列:表头与每一行必须共用同一组列宽,否则会错位。
const (
	lhbWClose = 56
	lhbWChg   = 62
	lhbWAmt   = 62
	lhbWNet   = 66
)

var (
	// 股票列与上榜原因列按比例伸缩,但基准宽度与最小宽度在表头 / 行里完全一致。
	lhbColName   = []s.Attr{s.Grow(1.1), s.Basis(110), s.MinWidth(96)}
	lhbColReason = []s.Attr{s.Grow(1.7), s.Basis(120), s.MinWidth(100)}
)

func (m *Model) lhbHead() {
	ui.Column().Style(s.MarginBottom(12), s.Gap(4)).Children(func() {
		ui.Text("龙虎榜").Style(s.FontSize(22), s.FontWeight(s.Bold))
		ui.Text("每个交易日收盘后更新 · 新浪 · 备选同花顺 · 单击看席位,双击跳到行情").Style(s.FontSize(11.5), s.TextColor(colT2))
	})
}

func (m *Model) lhbBar(c *ui.Context, st *lhbViewState) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.MarginBottom(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Background(colChip), s.Radius(8), s.Padding(2), s.Gap(2)).Children(func() {
			textBtn("◀", btnOpt{small: true, kind: btnPlain}, func() { m.lhbShiftDate(st, 1) })
			ui.Select(st.date, func() []string { return st.dates }).Label("交易日").Style(s.MinWidth(120), s.FontSize(12))
			textBtn("▶", btnOpt{small: true, kind: btnPlain}, func() { m.lhbShiftDate(st, -1) })
		})
		ui.Spacer()
		segmented([]segOpt{{"all", "全部上榜"}, {"inst", "有机构席位"}, {"watch", "自选相关"}},
			st.tab.Get, st.tab.Set)
	})
}

func (m *Model) lhbShiftDate(st *lhbViewState, delta int) {
	dates := st.dates
	if len(dates) == 0 {
		return
	}
	cur := st.date.Get()
	idx := 0
	for i, d := range dates {
		if d == cur {
			idx = i
			break
		}
	}
	next := idx + delta
	if next < 0 || next >= len(dates) {
		c := ui.Current()
		c.Toast("没有更多交易日")
		return
	}
	st.date.Set(dates[next])
}

func (m *Model) lhbFiltered(st *lhbViewState) []lhb.Entry {
	rows := st.entries
	tab := st.tab.Get()
	watch := m.watchStockSet()
	var out []lhb.Entry
	for _, e := range rows {
		switch tab {
		case "inst":
			if !e.HasInstitution && !entryHasInstitutionSeat(e) {
				continue
			}
		case "watch":
			if e.Full == "" || !watch[e.Full] {
				continue
			}
		}
		out = append(out, e)
	}
	return out
}

func entryHasInstitutionSeat(e lhb.Entry) bool {
	for _, s := range append(e.Buyers, e.Sellers...) {
		if s.Institution {
			return true
		}
	}
	return false
}

func (m *Model) lhbBody(c *ui.Context, st *lhbViewState) {
	rows := m.lhbFiltered(st)
	watch := m.watchStockSet()
	ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Wrap(true), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(520), s.MinWidth(0), s.Background(colCard), s.Radius(12), s.Padding(6, 8)).Children(func() {
			m.lhbTableHeader()
			if len(rows) == 0 {
				m.lhbEmpty("没有符合条件的上榜记录", nil)
				return
			}
			for _, e := range rows {
				e := e
				key := lhbEntryKey(e)
				sel := st.sel.Peek() == key
				ui.ButtonBase().Label(e.Name).OnClick(func() { st.sel.Set(key) }).OnPointer(func(ev ui.PointerEvent) {
					// 双击一行:跳到该股票的行情详情(单击只切换右侧席位)。
					if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks >= 2 && e.Full != "" {
						m.pickSymbol(e.Full)
					}
				}).Style(
					s.Width(s.Fill), s.Padding(2, 8), s.Radius(8), s.Cursor(s.CursorDefault), fadeColors,
					s.Hover(s.Background(colHover)),
					s.When(func() bool { return sel }, s.Background(colAccentSoft)),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.FontSize(12)).Children(func() {
						ui.Column().Style(lhbColName...).Children(func() {
							ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
								ui.Text(e.Name).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
								if e.Full != "" && watch[e.Full] {
									ui.Text("自选").Style(s.FontSize(9.5), s.PaddingX(5), s.Radius(4), s.Background(colAccentSoft), s.TextColor(colAccent))
								}
							})
							ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
								ui.Text(e.Code).Style(s.FontSize(10.5), s.TextColor(colT2), tnum)
								boardChip(e.Code, true)
							})
						})
						ui.Text(fmtPrice(e.Close, 2)).Style(s.Width(lhbWClose), tnum, s.TextAlign(s.End))
						ui.Text(fmtPercent(e.ChangePct)).Style(s.Width(lhbWChg), tnum, s.TextAlign(s.End),
							s.TextColor(m.trendColorOr(trendOfDiff(e.ChangePct, 0.005), colT2)))
						ui.Text(fmtLhbWan(e.TurnoverAmount)).Style(s.Width(lhbWAmt), tnum, s.TextAlign(s.End))
						ui.Text(fmtLhbWanYi(e.NetBuy)).Style(s.Width(lhbWNet), tnum, s.TextAlign(s.End),
							s.TextColor(m.trendColorOr(trendOfDiff(e.NetBuy, 0), colT2)))
						ui.Text(e.Reason).Style(lhbColReason...).Style(s.FontSize(10.5), s.TextColor(colT2), s.LineHeight(1.35))
					})
				})
			}
		})
		ui.Column().Style(s.Width(320), s.MinWidth(280), s.Background(colCard), s.Radius(12), s.Padding(14), s.Grow(0)).Children(func() {
			m.lhbDetailPanel(c, st)
		})
	})
}

func (m *Model) lhbTableHeader() {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(2, 8), s.FontSize(10.5), s.TextColor(colT3), s.MinHeight(24)).Children(func() {
		ui.Text("股票").Style(lhbColName...)
		ui.Text("收盘价").Style(s.Width(lhbWClose), s.TextAlign(s.End))
		ui.Text("涨跌幅").Style(s.Width(lhbWChg), s.TextAlign(s.End))
		ui.Text("成交额").Style(s.Width(lhbWAmt), s.TextAlign(s.End))
		ui.Text("净买入").Style(s.Width(lhbWNet), s.TextAlign(s.End))
		ui.Text("上榜原因").Style(lhbColReason...)
	})
}

func (m *Model) lhbDetailPanel(c *ui.Context, st *lhbViewState) {
	if st.detLoading.Peek() {
		ui.Text("加载席位…").Style(s.FontSize(12), s.TextColor(colT2))
		return
	}
	if st.detFailed.Peek() {
		m.lhbEmpty("席位明细加载失败", func() {
			key := st.sel.Get()
			st.sel.Set("")
			st.sel.Set(key)
		})
		return
	}
	ent := st.detail
	if ent == nil {
		ui.Text("选择左侧一只股票查看买卖席位").Style(s.FontSize(12), s.TextColor(colT2))
		return
	}
	ui.Row().Style(s.Justify(s.SpaceBetween), s.Align(s.Center), s.MarginBottom(6)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(ent.Name).Style(s.FontSize(15), s.FontWeight(s.Semibold))
			ui.Text(ent.Code).Style(s.FontSize(12), s.TextColor(colT2), tnum)
		})
		if ent.Full != "" {
			textBtn("查看行情", btnOpt{small: true}, func() {
				m.View.Set(ViewList)
				m.pickSymbol(ent.Full)
			})
		}
	})
	ui.Text(ent.Reason).Style(s.FontSize(11.5), s.TextColor(colT2), s.LineHeight(1.45), s.MarginBottom(8))
	ui.Row().Style(s.Gap(8), s.MarginBottom(10)).Children(func() {
		lhbStat("龙虎榜净买入", fmtLhbWanYi(ent.NetBuy), m.trendColorOr(trendOfDiff(ent.NetBuy, 0), colT1))
		lhbStat("成交额", fmtLhbWanYi(ent.TurnoverAmount), colT1)
		lhbStat("涨跌幅", fmtPercent(ent.ChangePct), m.trendColorOr(trendOfDiff(ent.ChangePct, 0.005), colT1))
	})
	ui.Text("买入前五席位").Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(m.UpColor.Peek()), s.MarginTop(4))
	m.lhbSeatList(ent.Buyers, true)
	ui.Text("卖出前五席位").Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(m.DownColor.Peek()), s.MarginTop(10))
	m.lhbSeatList(ent.Sellers, false)
}

func lhbStat(label, value string, color s.Color) {
	ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
		ui.Text(label).Style(s.FontSize(10.5), s.TextColor(colT2))
		ui.Text(value).Style(s.FontSize(14), s.FontWeight(s.Semibold), tnum, s.TextColor(color))
	})
}

func (m *Model) lhbSeatList(seats []lhb.Seat, buy bool) {
	if len(seats) == 0 {
		ui.Text("暂无席位数据").Style(s.FontSize(11.5), s.TextColor(colT3), s.PaddingY(4))
		return
	}
	c := m.UpColor.Peek()
	if !buy {
		c = m.DownColor.Peek()
	}
	for i, seat := range seats {
		if i >= 5 {
			break
		}
		seat := seat
		ui.Row().Style(s.Gap(6), s.MinHeight(24), s.Align(s.Center), s.FontSize(11.5)).Children(func() {
			ui.Text(fmt.Sprint(i+1)).Style(s.Width(16), s.TextColor(colT3), tnum)
			nameStyle := s.TextColor(colT1)
			if seat.Institution {
				nameStyle = s.TextColor(colAccent)
			}
			nameAttrs := []s.Attr{s.Grow(1), s.SingleLine(true), nameStyle}
			if seat.Institution {
				nameAttrs = append(nameAttrs, s.FontWeight(s.Semibold))
			}
			ui.Text(seat.Name).Style(nameAttrs...)
			ui.Text(fmtLhbWan(seat.Buy+seat.Sell)).Style(tnum, s.TextColor(c))
		})
	}
}

func (m *Model) loadLHBDetail(ctx context.Context, st *lhbViewState, gen uint64, ent lhb.Entry) {
	st.detLoading.Set(true)
	st.detFailed.Set(false)
	go func() {
		det, err := m.svc.LHB.DetailReason(ctx, ent.Code, ent.Date, ent.Reason)
		if gen != st.gen {
			return
		}
		m.post(func() {
			st.detLoading.Set(false)
			if err != nil {
				st.detFailed.Set(true)
				st.detail = nil
				return
			}
			st.detail = &det
			st.rev.Update(func(n int) int { return n + 1 })
		})
	}()
}

func (m *Model) lhbFindEntry(st *lhbViewState, key string) *lhb.Entry {
	for _, e := range st.entries {
		if lhbEntryKey(e) == key {
			ee := e
			return &ee
		}
	}
	return nil
}

func lhbEntryKey(e lhb.Entry) string {
	return e.Date + "|" + e.Code + "|" + e.Reason
}

func fmtLhbWan(v float64) string {
	if math.Abs(v) >= 10000 {
		return fmt.Sprintf("%.2f亿", v/10000)
	}
	return fmt.Sprintf("%.0f万", v)
}

func fmtLhbWanYi(v float64) string {
	return fmt.Sprintf("%.2f亿", v/10000)
}

func (m *Model) lhbSkeleton() {
	ui.Column().Style(s.Gap(8), s.PaddingY(20)).Children(func() {
		for i := 0; i < 6; i++ {
			ui.Box().Style(s.Width(s.Fill), s.Height(32), s.Radius(8), s.Background(colChip))
		}
	})
}

func (m *Model) lhbEmpty(msg string, retry func()) {
	ui.Column().Style(s.Width(s.Fill), s.PaddingY(36), s.Align(s.Center), s.Gap(10), s.TextColor(colT2)).Children(func() {
		ui.Text(msg).Style(s.FontSize(13))
		if retry != nil {
			textBtn("重试", btnOpt{small: true, kind: btnPrimary}, retry)
		}
	})
}
