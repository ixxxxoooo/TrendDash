package gui

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/market"
)

// 表格列宽:表头与数据行共用,保证对齐。
const (
	limitColPrice = 64
	limitColPct   = 64
	limitColExtra = 68
	limitColAmt   = 72
	limitColTurn  = 64
)

// limitView 涨跌停视图(涨停板 / 跌停板 / 炸板)。
func (m *Model) limitView(c *ui.Context) {
	st := newLimitViewState()
	m.limitStartPoll(c, st)

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		m.limitHead()
		ui.Dynamic(func() {
			st.rev.Get()
			_ = st.loading.Get()
			if st.loading.Get() {
				m.limitStatsSkeleton()
			} else if !st.failed.Get() {
				m.limitStats(st.pools.Stats)
			}
		})
		m.limitBar(st)
		ui.Dynamic(func() {
			st.rev.Get()
			_ = st.tab.Get()
			_ = st.loading.Get()
			_ = st.failed.Get()
			m.UpColor.Get()
			m.DownColor.Get()
			if st.loading.Get() {
				m.limitListShell(func() { m.lhbSkeleton() })
				return
			}
			if st.failed.Get() {
				m.limitListShell(func() {
					m.lhbEmpty("加载失败", func() { st.retry.Update(func(n int) int { return n + 1 }) })
				})
				return
			}
			m.limitList(st)
		})
		ui.Text("炸板 = 盘中触及涨停价但现价未封住。封板率 = 涨停 ÷ (涨停 + 炸板)。涨停价按前收盘与板块比例计算,可能与交易所有一个最小价位的误差。数据来自新浪全市场榜单。").Style(
			s.MarginTop(14), s.FontSize(11), s.TextColor(colT2), s.LineHeight(1.45))
	})
}

func (m *Model) limitHead() {
	ui.Column().Style(s.MarginBottom(12), s.Gap(4), s.Width(s.Fill)).Children(func() {
		ui.Text("涨跌停").Style(s.FontSize(22), s.FontWeight(s.Bold))
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.FontSize(11.5), s.TextColor(colT2), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.Gap(5), s.Align(s.Center), s.PaddingX(6), s.PaddingY(2), s.Radius(5),
				s.Background(colOk.Alpha(.16)), s.TextColor(colOk)).Children(func() {
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(colOk))
				ui.Text(func() string { return m.boardAShareSession() })
			})
			ui.Text("按各板块涨跌幅限制计算(主板 10% · 创业板 / 科创板 20% · 北交所 30% · ST 5%)")
			ui.Text("·").Style(s.TextColor(colT3))
			ui.Text("新浪全市场榜单")
		})
	})
}

func (m *Model) limitStatsSkeleton() {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.MarginBottom(10)).Children(func() {
		for i := 0; i < 4; i++ {
			ui.Box().Style(s.Grow(1), s.Height(52), s.Radius(10), s.Background(colCard))
		}
	})
}

func (m *Model) limitStats(stats market.LimitPoolStats) {
	cells := []struct {
		label string
		value string
		color s.Color
	}{
		{"涨停", fmt.Sprintf("%d", stats.LimitUp), m.UpColor.Peek()},
		{"跌停", fmt.Sprintf("%d", stats.LimitDown), m.DownColor.Peek()},
		{"炸板", fmt.Sprintf("%d", stats.Blast), colT1},
		{"封板率", fmt.Sprintf("%.0f%%", stats.SealRate), colT1},
	}
	if stats.MaxConsecutive > 0 {
		cells = append(cells, struct {
			label string
			value string
			color s.Color
		}{"连板最高", fmt.Sprintf("%d 板", stats.MaxConsecutive), m.UpColor.Peek()})
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.MarginBottom(10)).Children(func() {
		for _, cell := range cells {
			cell := cell
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Background(colCard), s.Radius(10), s.Padding(8, 12), s.Gap(4)).Children(func() {
				ui.Text(cell.label).Style(s.FontSize(11), s.TextColor(colT2))
				ui.Text(cell.value).Style(s.FontSize(18), s.FontWeight(s.Bold), tnum, s.TextColor(cell.color))
			})
		}
	})
}

func (m *Model) limitBar(st *limitViewState) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.MarginBottom(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
		ui.Dynamic(func() {
			st.rev.Get()
			stats := st.pools.Stats
			segmented([]segOpt{
				{"up", fmt.Sprintf("涨停板 %d", stats.LimitUp)},
				{"down", fmt.Sprintf("跌停板 %d", stats.LimitDown)},
				{"blast", fmt.Sprintf("炸板 %d", stats.Blast)},
			}, st.tab.Get, st.tab.Set)
		})
		ui.Spacer()
		ui.Text("点击一行查看行情").Style(s.FontSize(11), s.TextColor(colT3))
	})
}

func (m *Model) limitListShell(body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Background(colCard), s.Radius(12), s.Padding(6, 8), s.MinWidth(0)).Children(func() {
		body()
	})
}

func (m *Model) limitList(st *limitViewState) {
	tab := st.tab.Peek()
	blast := tab == "blast"
	var rows []market.LimitPoolRow
	switch tab {
	case "down":
		rows = st.pools.Down
	case "blast":
		rows = st.pools.Blast
	default:
		rows = st.pools.Up
	}
	extraTitle := "振幅"
	if blast {
		extraTitle = "最高涨幅"
	}
	ui.Column().Style(s.Width(s.Fill), s.Background(colCard), s.Radius(12), s.Padding(6, 8), s.MinWidth(0)).Children(func() {
		m.limitTableHeader(extraTitle)
		if len(rows) == 0 {
			msg := "暂无涨停板"
			switch tab {
			case "down":
				msg = "暂无跌停板"
			case "blast":
				msg = "暂无炸板"
			}
			m.lhbEmpty(msg, nil)
			return
		}
		for _, row := range rows {
			row := row
			m.limitTableRow(row, blast)
		}
	})
}

func (m *Model) limitTableHeader(extraTitle string) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(2, 8), s.FontSize(10.5), s.TextColor(colT3), s.MinHeight(24)).Children(func() {
		ui.Text("股票").Style(s.Grow(1.6), s.Basis(100), s.MinWidth(120))
		ui.Text("现价").Style(s.Width(limitColPrice), s.TextAlign(s.End))
		ui.Text("涨跌幅").Style(s.Width(limitColPct), s.TextAlign(s.End))
		ui.Text(extraTitle).Style(s.Width(limitColExtra), s.TextAlign(s.End))
		ui.Text("成交额").Style(s.Width(limitColAmt), s.TextAlign(s.End))
		ui.Text("换手率").Style(s.Width(limitColTurn), s.TextAlign(s.End))
	})
}

func (m *Model) limitTableRow(row market.LimitPoolRow, blast bool) {
	sym, _ := data.ParseSymbol(row.Full)
	code := sym.DisplayCode()
	ui.ButtonBase().Label(row.Name).OnClick(func() {
		m.pickSymbol(row.Full)
		m.View.Set(ViewList)
	}).Style(
		s.Width(s.Fill), s.Padding(2, 8), s.Radius(8), s.Cursor(s.CursorPointer), fadeColors,
		s.Hover(s.Background(colHover)),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.FontSize(12)).Children(func() {
			ui.Column().Style(s.Grow(1.6), s.Basis(100), s.MinWidth(120)).Children(func() {
				ui.Text(row.Name).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Text(code).Style(s.FontSize(10.5), s.TextColor(colT2), tnum)
					boardChip(code, true)
				})
			})
			ui.Text(fmtPrice(row.Price, 2)).Style(s.Width(limitColPrice), tnum, s.TextAlign(s.End))
			ui.Text(fmtPercent(row.ChangePct)).Style(s.Width(limitColPct), tnum, s.TextAlign(s.End),
				s.TextColor(m.trendColorOr(trendOfDiff(row.ChangePct, 0.005), colT2)))
			extra := fmtPlainPercent(row.Amplitude)
			extraColor := colT1
			if blast {
				extra = fmtPercent(row.HighPct)
				if row.HighPct > 0.005 {
					extraColor = m.UpColor.Peek()
				}
			}
			ui.Text(extra).Style(s.Width(limitColExtra), tnum, s.TextAlign(s.End), s.TextColor(extraColor))
			ui.Text(fmtLimitAmountYi(row.AmountYi)).Style(s.Width(limitColAmt), tnum, s.TextAlign(s.End))
			ui.Text(fmtPlainPercent(row.TurnoverPct)).Style(s.Width(limitColTurn), tnum, s.TextAlign(s.End))
		})
	})
}

func fmtLimitAmountYi(yi float64) string {
	if math.Abs(yi) < 0.005 {
		return "0.00亿"
	}
	return fmt.Sprintf("%.2f亿", yi)
}
