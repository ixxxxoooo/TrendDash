package gui

import (
	"context"
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/market"
)

type loadState int

const (
	loadIdle loadState = iota
	loadLoading
	loadOK
	loadFailed
)

// detailBottomPanels 详情页图表下方:资金流向 + 大盘环境(原型 dextra)。
func (m *Model) detailBottomPanels(sym data.Symbol, q *ui.Signal[QuoteVM], flowSt *ui.Signal[loadState], flowData *ui.Signal[market.StockFlow], flowRetry *ui.Signal[int], breadthVM *ui.Signal[breadthVM]) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.MarginTop(4), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			if market.SupportsStockFlow(sym) {
				m.stockFlowPanel(sym, flowSt, flowData, flowRetry)
			} else {
				// 指数 / 期货没有个股资金流向:不放一块写着「暂无」的空面板,改放全球联动,两块并排填满。
				m.globalLinkPanel(sym)
			}
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			m.marketEnvPanel(sym, q, breadthVM)
		})
	})
}

// detailLinkIDs 「全球联动」面板里展示的海外与港股指数。
var detailLinkIDs = []string{"fu100.HSI", "fu100.DJIA", "fu100.NDX", "fu100.SPX", "fu100.N225", "fu100.KS11", "fu100.GDAXI"}

// detailEnvSymbols 详情页底部「大盘环境 / 全球联动」需要的行情代码,详情打开期间由刷新协程一并取回。
func detailEnvSymbols() []string {
	return append([]string{"sh000001", "sz399001", "sz399006", "sh000300"}, detailLinkIDs...)
}

func (m *Model) globalLinkPanel(sym data.Symbol) {
	self := sym.Full()
	bottomPanel("全球联动", "新浪 · 腾讯", func() {
		ui.Column().Style(s.Gap(6)).Children(func() {
			for _, full := range detailLinkIDs {
				if full == self {
					continue
				}
				if _, ok := data.ParseSymbol(full); !ok {
					continue
				}
				full := full
				q := m.Quote(full)
				ui.ButtonBase().Label(boardPresetName(full)).OnClick(func() { m.pickSymbol(full) }).Style(
					s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.PaddingY(2), s.Radius(4), s.Hover(s.Background(colHover)),
				).Children(func() {
					ui.Text(boardPresetName(full)).Style(s.FontSize(11.5), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					ui.Text(m.quoteText(q, fPrice)).Style(s.FontSize(11.5), tnum)
					ui.Text(m.quoteText(q, fPct)).Style(s.FontSize(11.5), tnum, s.TextColor(m.quoteColorOr(q, fPct, colT1)), s.MinWidth(72), s.TextAlign(s.End))
				})
			}
		})
		ui.Text("各市场开收盘时间不同,已收盘的指数显示上一交易日收盘数据。").Style(s.FontSize(10.5), s.TextColor(colT3), s.MarginTop(4))
	})
}

func bottomPanel(title, sub string, body func()) {
	// Grow(1) + MinHeight:左右两块等高,没有数据时也不会缩成一条细线,上下不留难看的空白。
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(168), s.Background(colCard), s.Radius(12), s.Padding(14), s.Gap(8), s.FontSize(12)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Baseline), s.Gap(8)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold))
			if sub != "" {
				ui.Text(sub).Style(s.FontSize(11), s.TextColor(colT2))
			}
		})
		body()
	})
}

func (m *Model) stockFlowPanel(sym data.Symbol, st *ui.Signal[loadState], dataSig *ui.Signal[market.StockFlow], retry *ui.Signal[int]) {
	if !market.SupportsStockFlow(sym) {
		bottomPanel("资金流向", "", func() {
			ui.Text("该品种暂无资金流向").Style(s.FontSize(11.5), s.TextColor(colT2), s.PaddingY(12))
		})
		return
	}
	kind := "个股"
	if sym.Kind() == data.KindETF {
		kind = "ETF"
	}
	bottomPanel("资金流向", "新浪 · "+kind, func() {
		ui.Dynamic(func() {
			switch st.Get() {
			case loadLoading:
				flowSkeleton()
			case loadFailed:
				ui.Column().Style(s.Gap(8), s.PaddingY(10), s.Align(s.Center)).Children(func() {
					ui.Text("资金流向加载失败").Style(s.FontSize(11.5), s.TextColor(colT2))
					ui.ButtonBase().Label("重试").OnClick(func() { retry.Set(retry.Peek() + 1) }).Style(s.FontSize(11.5), s.PaddingX(12), s.PaddingY(5), s.Radius(6), s.Background(colChip))
				})
			default:
				m.UpColor.Get() // 红涨绿跌切换时重绘
				m.DownColor.Get()
				m.stockFlowBody(dataSig.Get())
			}
		})
	})
}

// watchStockFlow 在详情页生命周期内拉取个股资金流向(盘中 60s 刷新)。
func (m *Model) watchStockFlow(ctx context.Context, sym data.Symbol, st *ui.Signal[loadState], dataSig *ui.Signal[market.StockFlow], retry *ui.Signal[int]) {
	if !market.SupportsStockFlow(sym) {
		return
	}
	tick := func() {
		if m.svc == nil || m.svc.Market == nil {
			m.post(func() { st.Set(loadFailed) })
			return
		}
		trading := m.Clock.SessionAt(m.now()).Live()
		f, err := m.svc.Market.StockFlow(ctx, sym)
		if err != nil {
			m.post(func() { st.Set(loadFailed) })
			return
		}
		m.post(func() {
			dataSig.Set(f)
			st.Set(loadOK)
		})
		_ = trading
	}
	go func() {
		m.post(func() { st.Set(loadLoading) })
		tick()
		for {
			interval := time.Duration(0)
			if m.visible.Load() > 0 && m.Clock.SessionAt(m.now()).Live() {
				interval = 60 * time.Second
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
				if interval == 0 {
					return
				}
				tick()
			}
		}
	}()
	ui.Watch(retry.Get, func(_, _ int) { tick() })
}

func flowSkeleton() {
	ui.Column().Style(s.Gap(8), s.PaddingY(8)).Children(func() {
		for range 4 {
			ui.Box().Style(s.Width(s.Fill), s.Height(14), s.Radius(4), s.Background(colChip))
		}
		ui.Box().Style(s.Width(s.Fill), s.Height(48), s.Radius(6), s.Background(colChip), s.MarginTop(4))
	})
}

func (m *Model) stockFlowBody(f market.StockFlow) {
	main := f.Today.MainNet()
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				hintLabel("主力资金", "今日主力净流"+flowDirWord(main))
				ui.Text(fmtFlowYi(main, true)).Style(s.FontSize(22), s.FontWeight(s.Bold), tnum, s.TextColor(m.flowColor(main)))
			})
			ui.Spacer()
			if f.Turnover > 0 {
				pct := math.Abs(main) / f.Turnover * 100
				ui.Text(fmt.Sprintf("占成交额 %.1f%%", pct)).Style(s.FontSize(11), s.TextColor(colT2), tnum)
			}
		})
		ui.Text("主力 = 超大单 + 大单(新浪口径)").Style(s.FontSize(10.5), s.TextColor(colT3))
		flowTierRow("超大单", f.Today.ExtraLarge, m)
		flowTierRow("大单", f.Today.Large, m)
		flowTierRow("中单", f.Today.Medium, m)
		flowTierRow("小单", f.Today.Small, m)
		series := f.MainSeries10
		if len(series) == 0 {
			series = f.MainSeries5
		}
		if len(series) > 0 {
			ui.Column().Style(s.Gap(4), s.MarginTop(4)).Children(func() {
				ui.Text("近 5/10 日主力净额").Style(s.FontSize(10.5), s.TextColor(colT2))
				flowMiniBars(m, series)
			})
		}
	})
}

func flowDirWord(v float64) string {
	if v >= 0 {
		return "入"
	}
	return "出"
}

func flowTierRow(name string, v float64, m *Model) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(name).Style(s.Width(42), s.FontSize(11), s.TextColor(colT2))
		ui.Spacer()
		ui.Text(fmtFlowYi(v, true)).Style(s.FontSize(12), s.FontWeight(s.Medium), tnum, s.TextColor(m.flowColor(v)))
	})
}

func (m *Model) flowColor(v float64) s.Color {
	if v > 0 {
		return m.UpColor.Peek()
	}
	if v < 0 {
		return m.DownColor.Peek()
	}
	return colT1
}

func fmtFlowYi(v float64, signed bool) string {
	// v 单位:亿元
	abs := math.Abs(v)
	var body string
	switch {
	case abs >= 1:
		body = fmt.Sprintf("%.2f亿", abs)
	case abs >= 0.01:
		body = fmt.Sprintf("%.2f亿", abs)
	default:
		body = fmt.Sprintf("%.0f万", abs*10000)
	}
	if signed {
		if v > 0 {
			return "+" + body
		}
		if v < 0 {
			return "-" + body
		}
	}
	return body
}

func flowMiniBars(m *Model, series []float64) {
	mx := 0.0
	for _, v := range series {
		mx = math.Max(mx, math.Abs(v))
	}
	if mx < 1e-9 {
		mx = 1
	}
	ui.Box().Style(s.Width(s.Fill), s.Height(40)).Draw(func(p *ui.Painter, r ui.Rect) {
		n := len(series)
		if n == 0 {
			return
		}
		gap := float32(2)
		bw := (r.W - gap*float32(n-1)) / float32(n)
		midY := r.Y + r.H/2
		for i, v := range series {
			x := r.X + float32(i)*(bw+gap)
			h := float32(math.Abs(v) / mx * float64(r.H*0.45))
			if h < 1 {
				h = 1
			}
			bar := ui.Rect{X: x, Y: midY - h, W: bw, H: h * 2}
			if v >= 0 {
				bar.Y = midY - h
				bar.H = h
			} else {
				bar.Y = midY
				bar.H = h
			}
			col := m.UpColor.Peek()
			if v < 0 {
				col = m.DownColor.Peek()
			}
			p.Fill(bar, col.Alpha(.85), 2)
		}
		p.Line(r.X, midY, r.X+r.W, midY, .5, colSep)
	})
}

type breadthVM struct {
	st   loadState
	data market.Breadth
}

func (m *Model) marketEnvPanel(sym data.Symbol, q *ui.Signal[QuoteVM], vm *ui.Signal[breadthVM]) {
	bottomPanel("大盘环境", "腾讯 · 新浪", func() {
		ui.Dynamic(func() {
			v := vm.Get()
			if v.st == loadLoading {
				flowSkeleton()
				return
			}
			if v.st == loadFailed {
				ui.Text("暂不可用").Style(s.FontSize(11.5), s.TextColor(colT2), s.PaddingY(10))
				return
			}
			m.breadthBody(sym, q, v.data)
		})
	})
}

func (m *Model) watchBreadth(ctx context.Context, vm *ui.Signal[breadthVM]) {
	go func() {
		trading := m.Clock.SessionAt(m.now()).Live()
		if m.svc == nil || m.svc.Market == nil {
			m.post(func() { vm.Set(breadthVM{st: loadFailed}) })
			return
		}
		b, err := m.svc.Market.Breadth(ctx, trading)
		if err != nil {
			m.post(func() { vm.Set(breadthVM{st: loadFailed}) })
			return
		}
		m.post(func() { vm.Set(breadthVM{st: loadOK, data: b}) })
	}()
}

func (m *Model) breadthBody(sym data.Symbol, q *ui.Signal[QuoteVM], b market.Breadth) {
	tot := float64(b.Up + b.Down + b.Flat)
	if tot < 1 {
		tot = 1
	}
	amt := breadthAmountYi(b)
	ui.Column().Style(s.Gap(10)).Children(func() {
		indexEnvRows(m, sym)
		hairlineSpaced()
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text(fmt.Sprintf("%d 涨", b.Up)).Style(s.FontSize(12), s.FontWeight(s.Semibold), tnum, s.TextColor(m.UpColor))
			ui.Box().Style(s.Grow(1), s.Height(6), s.Radius(3), s.Overflow(s.Clip)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Box().Style(s.Height(s.Fill), s.Background(m.UpColor), s.Width(s.Percent(float32(float64(b.Up)/tot*100))))
					ui.Box().Style(s.Height(s.Fill), s.Background(colT3.Alpha(.35)), s.Width(s.Percent(float32(float64(b.Flat)/tot*100))))
					ui.Box().Style(s.Height(s.Fill), s.Background(m.DownColor), s.Width(s.Percent(float32(float64(b.Down)/tot*100))))
				})
			})
			ui.Text(fmt.Sprintf("跌 %d", b.Down)).Style(s.FontSize(12), s.FontWeight(s.Semibold), tnum, s.TextColor(m.DownColor))
		})
		ui.Row().Style(s.Gap(16), s.FontSize(11.5)).Children(func() {
			ui.Text(fmt.Sprintf("涨停 %d", b.LimitUp)).Style(tnum, s.TextColor(m.UpColor))
			ui.Text(fmt.Sprintf("跌停 %d", b.LimitDown)).Style(tnum, s.TextColor(m.DownColor))
			if amt > 0 {
				ui.Text("成交 "+fmtFlowYi(amt, false)).Style(tnum, s.TextColor(colT1))
			}
		})
		breadthHistMini(m, b.Histogram)
		if sym.Kind() != data.KindIndex && sym.Kind() != data.KindFuture && !sym.IsFuture() {
			m.relHS300(sym, q)
		}
	})
}

func breadthAmountYi(b market.Breadth) float64 {
	var sum float64
	for _, br := range b.Boards {
		sum += br.Amount
	}
	return sum
}

func indexEnvRows(m *Model, sym data.Symbol) {
	refs := []string{"sh000001", "sz399001", "sz399006"}
	self := sym.Full()
	ui.Column().Style(s.Gap(6)).Children(func() {
		for _, full := range refs {
			if full == self {
				continue
			}
			if _, ok := data.ParseSymbol(full); !ok {
				continue
			}
			q := m.Quote(full)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(m.SymbolName(full)).Style(s.FontSize(11.5), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				ui.Text(m.quoteText(q, fPrice)).Style(s.FontSize(11.5), tnum)
				ui.Text(m.quoteText(q, fPct)).Style(s.FontSize(11.5), tnum, s.TextColor(m.quoteColorOr(q, fPct, colT1)), s.MinWidth(72), s.TextAlign(s.End))
			})
		}
	})
}

func breadthHistMini(m *Model, hist [13]int) {
	mx := 0
	for _, v := range hist {
		if v > mx {
			mx = v
		}
	}
	if mx == 0 {
		return
	}
	ui.Column().Style(s.Gap(4), s.MarginTop(4)).Children(func() {
		ui.Text("涨跌分布").Style(s.FontSize(10.5), s.TextColor(colT2))
		ui.Box().Style(s.Width(s.Fill), s.Height(36)).Draw(func(p *ui.Painter, r ui.Rect) {
			n := len(hist)
			gap := float32(1)
			bw := (r.W - gap*float32(n-1)) / float32(n)
			for i, v := range hist {
				if v <= 0 {
					continue
				}
				h := float32(v) / float32(mx) * r.H
				x := r.X + float32(i)*(bw+gap)
				y := r.Y + r.H - h
				col := m.DownColor.Peek()
				if i >= 6 {
					col = m.UpColor.Peek()
				} else if i == 5 {
					col = colT3
				}
				p.Fill(ui.Rect{X: x, Y: y, W: bw, H: h}, col.Alpha(.8), 1)
			}
		})
	})
}

func (m *Model) relHS300(sym data.Symbol, q *ui.Signal[QuoteVM]) {
	hs := m.Quote("sh000300")
	// 相对沪深 300 的涨跌差:两边行情都在变,所以整行放进 Dynamic 里随行情刷新。
	ui.Dynamic(func() {
		vm := q.Get()
		hvm := hs.Get()
		if !vm.OK || !hvm.OK || vm.Q.PrevClose <= 0 || hvm.Q.PrevClose <= 0 {
			return
		}
		m.UpColor.Get()
		m.DownColor.Get()
		d := vm.Q.ChangePercent() - hvm.Q.ChangePercent()
		hairlineSpaced()
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			word := "跑赢"
			if d < 0 {
				word = "跑输"
			}
			ui.Text("相对沪深 300").Style(s.FontSize(11), s.TextColor(colT2))
			ui.Spacer()
			ui.Text(fmt.Sprintf("%s %.2f 个百分点", word, math.Abs(d))).Style(s.FontSize(12), s.FontWeight(s.Semibold), tnum, s.TextColor(m.flowColor(d)))
		})
	})
}
