package gui

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/market"
)

// 主窗口右侧详情:头部、大字号价格行、统计网格、分时 / K 线图、右侧盘口 / 概览 / 合约信息。
// 对应 prototype 的 TD.detailHtml 与 StockDetailView.swift。

// chartMode 图表模式。
const (
	modeMinute  = "minute"
	modeMinute5 = "minute5"
	modeDay     = "day"
	modeWeek    = "week"
	modeMonth   = "month"
)

func modePeriod(mode string) (data.KLinePeriod, bool) {
	switch mode {
	case string(data.PeriodM5), string(data.PeriodM15), string(data.PeriodM30), string(data.PeriodM60):
		return data.KLinePeriod(mode), true
	case modeMinute5:
		return "", false
	case modeDay:
		return data.PeriodDay, true
	case modeWeek:
		return data.PeriodWeek, true
	case modeMonth:
		return data.PeriodMonth, true
	}
	return "", false
}

// chartSource 是图表内容的来源(信号或备忘值)。
type chartSource interface {
	Get() chartContent
	Peek() chartContent
}

// chartState 图表区状态:决定是否盖上「加载中 / 失败 / 无数据」。
type chartState int

const (
	chartOK chartState = iota
	chartLoading
	chartFailed
	chartEmpty
)

// anyChanged 让信号在每次 Set 时都唤醒(承载含切片/指针、无法用 == 比较的状态)。
func anyChanged[T any](a, b T) bool { return false }

// detailView 构造某只标的的详情。每次选中项变化都会整体重建(轻量),并在清理时停止加载器。
func (m *Model) detailView(c *ui.Context, full string) {
	sym, ok := data.ParseSymbol(full)
	if !ok {
		emptyDetail()
		return
	}
	q := m.Quote(full)
	mode := ui.NewSignal(modeMinute)
	retry := ui.NewSignal(0)
	minuteSt := ui.NewSignalFunc(core.MinuteState{Loading: true}, anyChanged[core.MinuteState])
	klineSt := ui.NewSignalFunc(core.KLineState{Loading: true}, anyChanged[core.KLineState])
	fiveSt := ui.NewSignalFunc(fiveDayState{Loading: true}, anyChanged[fiveDayState])
	histSt := ui.NewSignal(m.histInitial(sym))
	hoverBar := ui.NewSignal(-1)
	view := ui.NewSignal(defaultKLineView(data.KLineVisibleCount)) // K 线视图窗口:一屏几根、向前翻到哪
	tipLines := ui.NewSignalFunc(tipLinesVM{}, anyChanged[tipLinesVM])
	tipAt := ui.NewSignal([2]float32{0, 0})
	tipShow := ui.NewSignal(false)

	// 分时加载器:随标的与重试次数重启。
	var stopMinute, stopKline func()
	startMinute := func() {
		if stopMinute != nil {
			stopMinute()
		}
		minuteSt.Set(core.MinuteState{Loading: true})
		stopMinute = m.Store.WatchMinute(sym, 10*time.Second, func(st core.MinuteState) {
			m.post(func() { minuteSt.Set(st) })
		})
	}
	startKline := func(p data.KLinePeriod) {
		adj := data.KLineAdjust(m.PrefsSig.Peek().KAdj)
		if stopKline != nil {
			stopKline()
		}
		klineSt.Set(core.KLineState{Loading: true})
		stopKline = m.Store.WatchKLine(sym, p, adj, klineRefreshEvery(p), func(st core.KLineState) {
			m.post(func() { klineSt.Set(st) })
		})
	}
	ui.Watch(func() int { return retry.Get() }, func(_, _ int) { startMinute() })
	var stopFive func()
	startFive := func() {
		if stopFive != nil {
			stopFive()
		}
		fiveSt.Set(fiveDayState{Loading: true})
		stopFive = m.watchFiveDay(sym, minuteSt, func(st fiveDayState) { m.post(func() { fiveSt.Set(st) }) })
	}
	ui.Watch(func() string { return fmt.Sprintf("%s#%d#%s", mode.Get(), retry.Get(), m.PrefsSig.Get().KAdj) }, func(_, _ string) {
		switch mode.Peek() {
		case modeMinute5:
			if stopKline != nil {
				stopKline()
				stopKline = nil
			}
			startFive()
		default:
			if stopFive != nil {
				stopFive()
				stopFive = nil
			}
			if p, ok := modePeriod(mode.Peek()); ok {
				startKline(p)
			} else if stopKline != nil {
				stopKline()
				stopKline = nil
			}
		}
		hoverBar.Set(-1)
	})
	// 换周期(分时 / 日K / 周K / 月K)时视图回到默认的最新一屏。
	ui.Watch(mode.Get, func(_, _ string) { view.Set(defaultKLineView(data.KLineVisibleCount)) })
	cancelHist := m.watchHistInfo(sym, histSt)
	flowSt := ui.NewSignal(loadLoading)
	flowData := ui.NewSignalFunc(market.StockFlow{}, func(a, b market.StockFlow) bool { return reflect.DeepEqual(a, b) })
	flowRetry := ui.NewSignal(0)
	breadthSig := ui.NewSignalFunc(breadthVM{st: loadLoading}, func(a, b breadthVM) bool { return reflect.DeepEqual(a, b) })
	panelCtx, panelCancel := context.WithCancel(context.Background())
	m.detailEnv.Add(1)
	m.trackDetailSym(full, +1)
	m.Sched.Reschedule()
	// 详情标的还没有行情(不在自选里 / 上一轮取失败)时,立刻补取一次。
	if _, has := m.Store.Quote(sym); !has {
		m.ForceRefresh()
	}
	ui.OnCleanup(func() {
		m.detailEnv.Add(-1)
		m.trackDetailSym(full, -1)
		cancelHist()
		panelCancel()
		m.stopStockTags(sym)
		if stopMinute != nil {
			stopMinute()
		}
		if stopKline != nil {
			stopKline()
		}
		if stopFive != nil {
			stopFive()
		}
	})
	m.watchStockFlow(panelCtx, sym, flowSt, flowData, flowRetry)
	m.watchBreadth(panelCtx, breadthSig)

	// 图表内容:随模式、数据与涨跌色偏好变化。
	content := ui.NewMemoFunc(func() chartContent {
		redUp, stealth := m.RedUp.Get(), m.Stealth.Get()
		prefs := m.PrefsSig.Get()
		switch mode.Get() {
		case modeMinute5:
			st := fiveSt.Get()
			if len(st.FD.Days) == 0 {
				return nil
			}
			return newFiveDayMinuteChart(st.FD, prefs.KAuction && hasAuction(sym), redUp, stealth)
		}
		if _, isK := modePeriod(mode.Get()); isK {
			st := klineSt.Get()
			if st.Series == nil || len(st.Series.Bars) == 0 {
				return nil
			}
			return newKLineChart(*st.Series, view.Get(), prefs.KInd, redUp, stealth)
		}
		st := minuteSt.Get()
		if st.Series == nil || len(st.Series.Bars) == 0 {
			return nil
		}
		base := &minuteChart{series: *st.Series, redUp: redUp, stealth: stealth}
		if !prefs.KAuction || !hasAuction(sym) {
			return base
		}
		return m.wrapAuctionMinute(sym, base, q.Get())
	}, func(a, b chartContent) bool {
		if a == nil || b == nil {
			return a == nil && b == nil
		}
		return a.same(b)
	})
	state := ui.NewMemo(func() chartState {
		if content.Get() != nil {
			return chartOK
		}
		var loading, failed bool
		switch mode.Get() {
		case modeMinute5:
			st := fiveSt.Get()
			loading, failed = st.Loading, st.Failed
		default:
			if _, isK := modePeriod(mode.Get()); isK {
				st := klineSt.Get()
				loading, failed = st.Loading, st.Failed
			} else {
				st := minuteSt.Get()
				loading, failed = st.Loading, st.Failed
			}
		}
		switch {
		case failed:
			return chartFailed
		case loading:
			return chartLoading
		}
		return chartEmpty
	})

	nav := m.newKLineNav(klineSt, view, func() bool { _, isK := modePeriod(mode.Get()); return isK })
	flash := m.tickFlash(q)
	// 刷新:强制重取行情,并让分时 / K 线 / 资金流向重新加载。
	refreshAll := func() {
		m.Store.Invalidate(sym)
		m.ForceRefresh()
		retry.Update(func(n int) int { return n + 1 })
		flowRetry.Update(func(n int) int { return n + 1 })
	}
	m.detailHeader(c, sym, q, refreshAll)
	m.quoteFailBanner(q, refreshAll)
	m.detailPriceRow(sym, q, flash)
	m.detailStats(sym, q)
	ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(8)).Children(func() {
			m.chartHead(c, sym, q, mode, content, hoverBar, klineSt, view, histSt)
			m.histBanner(histSt, sym, mode, c)
			m.chartArea(sym, mode, content, state, hoverBar, retry, nav, tipLines, tipAt, tipShow)
			klineTipOverlay(tipLines, tipAt, func() bool { return tipShow.Get() })
		})
		ui.Box().Style(s.Width(236), s.NoShrink(true)).Children(func() {
			switch k := sym.Kind(); {
			case k == data.KindIndex:
				m.indexInfo(sym, q, minuteSt)
			case k == data.KindFuture:
				m.futureInfo(sym, q, minuteSt)
			default:
				m.orderBook(sym, q)
			}
		})
	})
	m.detailBottomPanels(sym, q, flowSt, flowData, flowRetry, breadthSig)
}

// emptyDetail 未选中任何标的时的占位。
func emptyDetail() {
	ui.Column().Style(s.Width(s.Fill), s.Height(360), s.Align(s.Center), s.Justify(s.Center), s.Gap(14), s.TextColor(colT2)).Children(func() {
		ui.Icon(icon("chart")).Style(s.Width(40), s.Height(40), s.TextColor(colT3))
		ui.Text("在左侧选择一只自选股").Style(s.FontSize(13))
	})
}

// detailHeader 名称、市场代码、板块标签,右侧两个开关按钮(固定到菜单栏 / 加入悬浮窗)。
func (m *Model) detailHeader(c *ui.Context, sym data.Symbol, q *ui.Signal[QuoteVM], onRefresh func()) {
	full := sym.Full()
	pinned := func() bool { return contains(m.PrefsSig.Get().Pinned, full) }
	floating := func() bool { return contains(m.PrefsSig.Get().FloatingSymbols, full) }
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Baseline), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(10), s.Align(s.Baseline)).Children(func() {
			ui.Text(func() string {
				if v := q.Get(); v.OK && v.Q.Name != "" {
					return v.Q.Name
				}
				return m.SymbolName(full)
			}).Style(s.FontSize(22), s.FontWeight(s.Bold), s.SingleLine(true), s.NoShrink(true))
			ui.Text(sym.MarketTag()+" "+sym.DisplayCode()).Style(s.FontSize(13), s.TextColor(colT2), tnum, s.NoShrink(true))
			if isAShare(sym) {
				boardChipFor(sym, false) // 主板 / 创业板 / 科创板 / 北交所
			} else {
				kindTag(sym.Kind())
			}
			m.detailInlineTags(sym)
		})
		ui.Row().Style(s.Gap(8), s.AlignSelf(s.Center), s.NoShrink(true)).Children(func() {
			iconBtn("refresh", "刷新行情与图表", nil, func() {
				onRefresh()
				c.Toast("正在重新获取数据…")
			})
			iconBtn("pin", "固定到菜单栏显示", pinned, func() {
				if m.TogglePinned(full) {
					c.Toast(fmt.Sprintf("已固定「%s」到菜单栏(最多 %d 只)", m.SymbolName(full), core.MaxPinned))
				} else {
					c.Toast(fmt.Sprintf("已取消固定「%s」", m.SymbolName(full)))
				}
			})
			iconBtn("bell", "价格提醒", func() bool { return m.hasActiveAlert(full) }, func() { m.AlertFor.Set(full) })
			iconBtn("windows", "加入悬浮迷你窗", floating, func() {
				if m.ToggleFloating(full) {
					c.Toast("已加入悬浮窗")
				} else {
					c.Toast("已移出悬浮窗")
				}
			})
		})
	})
}

// detailPriceRow 大字号现价、涨跌额/幅、行情时间与数据源。
func (m *Model) detailPriceRow(sym data.Symbol, q *ui.Signal[QuoteVM], flash func() s.Color) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(14), s.MarginTop(6), s.MarginBottom(8)).Children(func() {
		ui.Text(m.quoteText(q, fPrice)).Style(
			s.FontSize(38), s.FontWeight(s.Bold), s.LetterSpacing(-.8), s.LineHeight(1.05), tnum, s.NoWrap(true),
			s.PaddingX(6), s.Radius(8), s.Background(flash), s.TextColor(m.quoteColorOr(q, fPrice, colT1)),
		)
		ui.Column().Style(s.Gap(0)).Children(func() {
			for _, f := range []field{fChg, fPct} {
				ui.Text(m.quoteText(q, f)).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.LineHeight(1.2), tnum,
					s.TextColor(m.quoteColorOr(q, fPrice, colT1)))
			}
		})
		ui.Spacer()
		ui.Column().Style(s.Align(s.End), s.Gap(3)).Children(func() {
			m.sessionTag(!sym.IsFuture(), 11)
			ui.Text(func() string { return m.quoteTimeText(q.Get()) }).Style(s.FontSize(11), s.TextColor(colT2), tnum)
			ui.Show(func() bool { return q.Get().OK && q.Get().Q.Source != "" }, func() {
				ui.Row().Style(s.Gap(4), s.Align(s.Center), s.TextColor(colT3)).Children(func() {
					ui.Icon(icon("antenna")).Style(s.Width(11), s.Height(11))
					ui.Text(func() string { return q.Get().Q.Source.DisplayName() }).Style(s.FontSize(10))
				})
			})
		})
	})
}

// quoteTimeText 「行情时间 [日期 ]HH:mm:ss」;没有行情时退回「更新于」或「等待行情」。
func (m *Model) quoteTimeText(vm QuoteVM) string {
	if vm.OK && !vm.Q.Time.IsZero() {
		day := ""
		if !chinatime.IsSameDay(vm.Q.Time, m.NowSig.Get()) {
			day = chinatime.DayString(vm.Q.Time) + " "
		}
		return "行情时间 " + day + fmtClock(vm.Q.Time)
	}
	if t := m.StatusSig.Get().LastUpdate; !t.IsZero() {
		return "更新于 " + fmtClock(t)
	}
	return "等待行情"
}

// detailStats 统计网格:只展示有数据的字段(指数无成交量/换手率、期货无换手率时直接隐藏)。
func (m *Model) detailStats(sym data.Symbol, q *ui.Signal[QuoteVM]) {
	isFuture := sym.Kind() == data.KindFuture
	prevTitle := "昨收"
	if isFuture {
		prevTitle = "昨结"
	}
	type shape struct{ ok, open, vol, amt, oi, turn, amp bool }
	key := func() shape {
		v := q.Get()
		if !v.OK {
			return shape{}
		}
		x := v.Q
		return shape{true, x.Open > 0, x.Volume > 0, x.Amount > 0,
			isFuture && x.OpenInterest != nil && *x.OpenInterest > 0,
			!isFuture && x.Turnover != nil, x.PrevClose > 0 && x.High > x.Low}
	}
	ui.DynamicOn(key, func(k shape) {
		ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(5, s.Fr(1))), s.Gap(6), s.MarginBottom(10)).Children(func() {
			colored := func(f field) func() s.Color {
				return func() s.Color {
					v := q.Get()
					t := v.trend(f)
					if t == data.TrendFlat {
						return colT1
					}
					return m.trendColor(t)
				}
			}
			plain := func() s.Color { return colT1 }
			cell := func(title string, txt func() string, col func() s.Color) { statHintCell(title, txt, col) }
			if !k.ok {
				for _, t := range []string{"今开", prevTitle, "最高", "最低"} {
					cell(t, func() string { return "--" }, plain)
				}
				return
			}
			if k.open {
				cell("今开", m.quoteText(q, fOpen), colored(fOpen))
			}
			cell(prevTitle, m.quoteText(q, fPrev), plain)
			cell("最高", m.quoteText(q, fHigh), colored(fHigh))
			cell("最低", m.quoteText(q, fLow), colored(fLow))
			if k.vol {
				cell("成交量", func() string { return volumeText(q.Get().Q) }, plain)
			}
			if k.amt {
				cell("成交额", func() string { return fmtAmount(q.Get().Q.Amount) }, plain)
			}
			if k.oi {
				cell("持仓量", func() string {
					if oi := q.Get().Q.OpenInterest; oi != nil {
						return fmtVolume(*oi)
					}
					return "--"
				}, plain)
			}
			if k.turn {
				cell("换手率", func() string {
					if t := q.Get().Q.Turnover; t != nil {
						return fmtPlainPercent(*t)
					}
					return "--"
				}, plain)
			}
			if k.amp {
				cell("振幅", m.quoteText(q, fAmp), plain)
			}
			if tagEligible(sym) && k.ok {
				limit := func(up bool) func() string {
					return func() string {
						v := q.Get().Q
						if v.PrevClose <= 0 {
							return "--"
						}
						hi, lo := tagLimitPrices(v.PrevClose, tagLimitRatio(sym, v.Name))
						if up {
							return fmtPrice(hi, v.Decimals())
						}
						return fmtPrice(lo, v.Decimals())
					}
				}
				cell("涨停价", limit(true), func() s.Color { return m.UpColor.Get() })
				cell("跌停价", limit(false), func() s.Color { return m.DownColor.Get() })
			}
		})
	})
}

// volumeText 成交量文本:全球指数(美股指数等)以股计,其余以手计。
func volumeText(q data.Quote) string {
	if !(q.Symbol.IsFuture() && q.Symbol.Kind() == data.KindIndex) {
		return fmtVolume(q.Volume)
	}
	switch {
	case q.Volume >= 100_000_000:
		return fmt.Sprintf("%.2f亿股", q.Volume/100_000_000)
	case q.Volume >= 10_000:
		return fmt.Sprintf("%.2f万股", q.Volume/10_000)
	}
	return fmt.Sprintf("%.0f股", q.Volume)
}

// statHintCell 统计格;标题可悬停查看指标说明(见 tags.HintFor)。
func statHintCell(title string, txt func() string, col func() s.Color) {
	ui.Column().Style(s.Background(colCard), s.Radius(8), s.PaddingX(9), s.PaddingY(4), s.Gap(1), s.MinWidth(0)).Children(func() {
		hintLabel(title, title)
		ui.Text(txt).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), tnum, s.NoWrap(true), s.TextColor(col))
	})
}

// chartHead 图表头:模式分段控件、K 线悬停信息栏或提示、右侧图例。
func (m *Model) chartHead(_ *ui.Context, sym data.Symbol, q *ui.Signal[QuoteVM], mode *ui.Signal[string], content chartSource, hoverBar *ui.Signal[int], klineSt *ui.Signal[core.KLineState], view *ui.Signal[klineView], hist *ui.Signal[histUIState]) {
	prevTitle := "昨收"
	if sym.Kind() == data.KindFuture {
		prevTitle = "昨结"
	}
	isK := func() bool { _, ok := modePeriod(mode.Get()); return ok }
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
		// 顺序:分时、日、周、月,然后是 5日(5 日分时),最后是 5分 / 15分 / 30分 / 60分。
		opts := []segOpt{{modeMinute, "分时"}, {modeDay, "日"}, {modeWeek, "周"}, {modeMonth, "月"}}
		if hasAuction(sym) {
			opts = append(opts, segOpt{modeMinute5, "5日"})
		}
		if data.SupportsMinuteKLine(sym) { // 期货 / 全球指数暂无分钟 K 线,不显示这些周期
			for _, p := range []data.KLinePeriod{data.PeriodM5, data.PeriodM15, data.PeriodM30, data.PeriodM60} {
				opts = append(opts, segOpt{string(p), p.Title()})
			}
		}
		segmentedPad(opts, mode.Get, mode.Set, 8)
		ui.Show(isK, func() { m.klineControls(klineSt, view) })
		ui.Show(func() bool { return !isK() && hasAuction(sym) }, func() {
			chip("竞价", func() bool { return m.PrefsSig.Get().KAuction }, func() {
				m.UpdatePrefs(func(d *core.PrefsData) { d.KAuction = !d.KAuction })
			})
		})
		ui.Show(isK, func() {
			ui.DynamicOn(mode.Get, func(md string) {
				if p, ok := modePeriod(md); ok && !p.IsMinute() {
					m.histBadgeRow(sym, p, hist)
				}
			})
		})
		ui.Spacer()
		ui.Show(func() bool { return !isK() }, func() {
			legend(func() s.Color { return m.trendColorOr(q.Get().trend(fPrice), m.UpColor.Get()) }, "分时")
			legend(colWarn, "均价")
			legend(colT2, prevTitle)
		})
	})
	ui.Show(isK, func() { m.klineOptions(sym, mode, klineSt, hoverBar, view) })
	ui.Show(func() bool {
		return isK() && klineSt.Get().Series != nil
	}, func() {
		m.klineRangeBar(klineSt, hoverBar, view)
	})
}

// trendColorOr 平盘时取 fallback。
func (m *Model) trendColorOr(t data.Trend, fallback s.Color) s.Color {
	if t == data.TrendFlat {
		return fallback
	}
	return m.trendColor(t)
}

// legend 图例项:12x2 色条 + 文字。
func legend(col any, title any) {
	ui.Row().Style(s.Gap(4), s.Align(s.Center), s.FontSize(10), s.TextColor(colT2)).Children(func() {
		var bg s.Attr
		switch c := col.(type) {
		case func() s.Color:
			bg = s.Background(c)
		case s.Color:
			bg = s.Background(c)
		}
		ui.Box().Style(s.Width(12), s.Height(2), s.Radius(1), bg)
		switch v := title.(type) {
		case string:
			ui.Text(v).Style(s.NoWrap(true))
		case func() string:
			ui.Text(v).Style(s.NoWrap(true), tnum)
		}
	})
}

// klineRangeBar 可见 K 线区间的日期范围与根数(开高低收改由悬浮窗展示)。
func (m *Model) klineRangeBar(klineSt *ui.Signal[core.KLineState], hoverBar *ui.Signal[int], view *ui.Signal[klineView]) {
	ui.Row().Style(s.Width(s.Fill), s.FontSize(10.5), tnum, s.PaddingLeft(4), s.Align(s.Center)).Children(func() {
		ui.Dynamic(func() {
			st := klineSt.Get()
			if st.Series == nil || len(st.Series.Bars) == 0 {
				return
			}
			se := *st.Series
			n := len(se.Bars)
			start, end := view.Get().window(n)
			_ = hoverBar.Get()
			ui.Text(klineRangeText(se, start, end)).Style(s.TextColor(colT2), s.NoWrap(true))
		})
	})
}

// chartArea 图表区:画布 + 加载 / 失败 / 无数据覆盖层。
func (m *Model) chartArea(sym data.Symbol, mode *ui.Signal[string], content chartSource, state *ui.Memo[chartState], hoverBar, retry *ui.Signal[int], nav *chartNav,
	tipLines *ui.Signal[tipLinesVM], tipAt *ui.Signal[[2]float32], tipShow *ui.Signal[bool]) {
	holder := ui.NewSignalFunc(chartContent(nil), func(a, b chartContent) bool { return false })
	ui.Watch(func() chartContent { return content.Get() }, func(c, _ chartContent) { holder.Set(c) })
	ui.Box().Style(s.Width(s.Fill), s.Height(310), s.Position(s.Relative)).Children(func() {
		var host ui.Element
		host = m.chartHost(holder, 310, func(idx int, ok bool) {
			if _, isK := modePeriod(mode.Peek()); isK {
				if ok {
					hoverBar.Set(idx)
				} else {
					hoverBar.Set(-1)
				}
			}
		}, nav, func(x, y float32, _ int, ok bool, lines []tipLine) {
			tipShow.Set(ok && len(lines) > 0)
			if ok && len(lines) > 0 {
				tipLines.Set(tipLinesVM{Lines: lines})
				// 预估宽高用于靠边翻转;Overlay 用窗口坐标,所以再加上图表元素在窗口里的原点。
				tw, th := float32(230), 16*float32(len(lines))+14
				hb := host.Bounds()
				px, py := placeTipBox(x, y, tw, th, hb.W, hb.H)
				tipAt.Set([2]float32{hb.X + px, hb.Y + py})
			}
		})
		ui.Show(func() bool { return state.Get() != chartOK }, func() {
			ui.Column().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill),
				s.Background(colWin), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.TextColor(colT2),
			).Children(func() {
				period := func() string {
					if _, isK := modePeriod(mode.Get()); isK {
						return "K 线"
					}
					return "分时"
				}
				ui.DynamicOn(state.Get, func(st chartState) {
					switch st {
					case chartLoading:
						ui.Spinner()
						ui.Text(func() string { return period() + "加载中…" }).Style(s.FontSize(12))
					case chartFailed:
						ui.Icon(icon("warn")).Style(s.Width(26), s.Height(26), s.TextColor(colT3))
						ui.Text(func() string { return period() + "加载失败(腾讯、新浪均无响应)" }).Style(s.FontSize(12))
						ui.Text("正在自动重试(退避 2/4/8/16/20 秒)").Style(s.FontSize(11), s.TextColor(colT3))
						textBtn("立即重试", btnOpt{}, func() { retry.Update(func(n int) int { return n + 1 }) })
					default:
						ui.Icon(icon("chart")).Style(s.Width(26), s.Height(26), s.TextColor(colT3))
						ui.Text(func() string { return "暂无" + period() + "数据" }).Style(s.FontSize(12))
					}
				})
			})
		})
	})
}

// ---------- 右侧面板 ----------

// panel 右侧信息面板外壳:card 底、圆角 12、内边距 14。
func panel(fn func()) {
	ui.Column().Style(s.Width(s.Fill), s.Background(colCard), s.Radius(12), s.Padding(14), s.FontSize(12), s.MinHeight(280)).Children(fn)
}

func panelTitle(title, sub string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Baseline), s.MarginBottom(10)).Children(func() {
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold))
		ui.Spacer()
		if sub != "" {
			ui.Text(sub).Style(s.FontSize(11), s.TextColor(colT2))
		}
	})
}

// infoRow 信息行:左标题(灰),右数值(加粗等宽,可着色)。
func infoRow(title string, value func() string, col func() s.Color) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.PaddingY(3)).Children(func() {
		ui.Text(title).Style(s.FontSize(11), s.TextColor(colT2))
		ui.Spacer()
		ui.Text(value).Style(s.FontSize(12.5), s.FontWeight(s.Medium), tnum, s.TextColor(col))
	})
}

func plainColor() s.Color { return colT1 }

func static(v string) func() string { return func() string { return v } }

// orderBook 五档盘口:卖五…卖一、买一…买五,带挂单量底色条与买卖盘比例。
func (m *Model) orderBook(sym data.Symbol, q *ui.Signal[QuoteVM]) {
	hasDepth := ui.NewMemo(func() bool {
		v := q.Get()
		return v.OK && (len(v.Q.Asks) > 0 || len(v.Q.Bids) > 0)
	})
	panel(func() {
		panelTitle("五档盘口", "价格 / 手")
		ui.Show(hasDepth.Get, func() {
			for n := 5; n >= 1; n-- {
				m.depthRow(fmt.Sprintf("卖%d", n), n, true, q)
			}
			ui.Box().Style(s.Width(s.Fill), s.Height(.5), s.Background(colSep), s.MarginY(5))
			for n := 1; n <= 5; n++ {
				m.depthRow(fmt.Sprintf("买%d", n), n, false, q)
			}
			m.depthRatio(q)
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(200), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
				ui.Icon(icon("grip")).Style(s.Width(20), s.Height(20), s.TextColor(colT3))
				ui.Text(func() string {
					v := q.Get()
					switch {
					case !v.OK:
						return "等待行情…"
					case v.Q.Source == data.ProviderEastmoney:
						return "当前行情源不含五档\n请切换到腾讯或新浪数据源"
					}
					return "暂无盘口数据"
				}).Style(s.FontSize(11), s.TextColor(colT2), s.TextAlign(s.Center))
			})
		})
	})
}

func depthMax(v QuoteVM) float64 {
	mx := 1.0
	for _, l := range v.Q.Asks {
		mx = math.Max(mx, l.Volume)
	}
	for _, l := range v.Q.Bids {
		mx = math.Max(mx, l.Volume)
	}
	return mx
}

func depthLevel(v QuoteVM, n int, ask bool) (data.PriceLevel, bool) {
	ls := v.Q.Bids
	if ask {
		ls = v.Q.Asks
	}
	if n-1 < len(ls) {
		return ls[n-1], true
	}
	return data.PriceLevel{}, false
}

// depthRow 一档盘口:标题、价格(按相对昨收着色)、挂单量;底部为随挂单量变化的色条。
func (m *Model) depthRow(title string, n int, ask bool, q *ui.Signal[QuoteVM]) {
	ui.Box().Style(s.Width(s.Fill), s.Height(22), s.Position(s.Relative)).Children(func() {
		// 底色条:买盘用「涨」色,卖盘用「跌」色(与 A 股软件习惯一致)。
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(2), s.Right(0), s.Height(18), s.Radius(3),
			s.Background(func() s.Color {
				if ask {
					return m.DownColor.Get().Alpha(.18)
				}
				return m.UpColor.Get().Alpha(.18)
			}),
			s.Width(func() s.Length {
				v := q.Get()
				if l, ok := depthLevel(v, n, ask); ok {
					return s.Percent(float32(l.Volume / depthMax(v) * 70))
				}
				return s.Px(0)
			}),
		)
		ui.Row().Style(s.Position(s.Relative), s.Width(s.Fill), s.Height(22), s.Align(s.Center), s.PaddingX(2)).Children(func() {
			ui.Text(title).Style(s.Width(34), s.FontSize(12), s.TextColor(colT2))
			ui.Text(func() string {
				v := q.Get()
				if l, ok := depthLevel(v, n, ask); ok {
					return fmtPrice(l.Price, v.Q.Decimals())
				}
				return "--"
			}).Style(s.Grow(1), s.FontSize(12), s.FontWeight(s.Semibold), tnum, s.TextColor(func() s.Color {
				v := q.Get()
				if l, ok := depthLevel(v, n, ask); ok {
					return m.trendColorOr(trendOfDiff(l.Price-v.Q.PrevClose, 1e-9), colT1)
				}
				return colT2
			}))
			ui.Text(func() string {
				if l, ok := depthLevel(q.Get(), n, ask); ok {
					return fmtDepthVolume(l.Volume)
				}
				return "--"
			}).Style(s.Width(54), s.TextAlign(s.End), s.FontSize(11.5), tnum)
		})
	})
}

// depthRatio 买卖盘比例条。
func (m *Model) depthRatio(q *ui.Signal[QuoteVM]) {
	ratio := func() float64 {
		var buy, sell float64
		for _, l := range q.Get().Q.Bids {
			buy += l.Volume
		}
		for _, l := range q.Get().Q.Asks {
			sell += l.Volume
		}
		return buy / math.Max(buy+sell, 1)
	}
	ui.Column().Style(s.Width(s.Fill), s.MarginTop(10), s.Gap(4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.FontSize(10.5)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("买盘 %d%%", int(ratio()*100)) }).Style(s.TextColor(m.UpColor))
			ui.Spacer()
			ui.Text(func() string { return fmt.Sprintf("卖盘 %d%%", int((1-ratio())*100)) }).Style(s.TextColor(m.DownColor))
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(4), s.Radius(2), s.Gap(1), s.Overflow(s.Clip)).Children(func() {
			ui.Box().Style(s.Height(s.Fill), s.Background(m.UpColor), s.Grow(func() float32 { return float32(ratio()) }), s.Basis(0))
			ui.Box().Style(s.Height(s.Fill), s.Background(m.DownColor), s.Grow(func() float32 { return float32(1 - ratio()) }), s.Basis(0))
		})
	})
}

// sessionLines 交易时段文案:优先取分时序列的横轴,否则按 A 股默认。
func sessionLines(sym data.Symbol, st *ui.Signal[core.MinuteState]) []string {
	if v := st.Get(); v.Series != nil {
		return v.Series.AxisOrDefault().SessionTexts()
	}
	if !sym.IsFuture() {
		return data.AShareAxis.SessionTexts()
	}
	return nil
}

// indexInfo 指数概览:日内区间条、较开盘/前收、振幅、市场与代码、交易时段、数据源。
func (m *Model) indexInfo(sym data.Symbol, q *ui.Signal[QuoteVM], st *ui.Signal[core.MinuteState]) {
	panel(func() {
		panelTitle("指数概览", "")
		ui.Show(func() bool { v := q.Get(); return v.OK && v.Q.High > v.Q.Low }, func() { m.rangeBar(q) })
		ui.Show(func() bool { v := q.Get(); return v.OK && v.Q.Open > 0 }, func() {
			infoRow("较开盘", func() string {
				v := q.Get().Q
				return fmtPercent((v.Price - v.Open) / v.Open * 100)
			}, func() s.Color { v := q.Get().Q; return m.trendColorOr(trendOfDiff(v.Price-v.Open, 1e-9), colT1) })
		})
		ui.Show(func() bool { return q.Get().OK }, func() {
			infoRow("较前收", m.quoteText(q, fChg), m.quoteColorOr(q, fPrice, colT1))
		})
		ui.Show(func() bool { v := q.Get(); return v.OK && v.Q.PrevClose > 0 && v.Q.High > v.Q.Low }, func() {
			infoRow("日内振幅", m.quoteText(q, fAmp), plainColor)
		})
		market := "A 股指数"
		if sym.IsFuture() {
			market = "全球指数"
		}
		infoRow("市场", static(market), plainColor)
		infoRow("代码", static(sym.DisplayCode()), plainColor)
		hairlineSpaced()
		ui.Text(map[bool]string{true: "交易时段(交易所当地时间)", false: "交易时段"}[sym.IsFuture()]).Style(s.FontSize(11), s.TextColor(colT2), s.MarginBottom(4))
		ui.Dynamic(func() {
			for _, t := range sessionLines(sym, st) {
				ui.Text(t).Style(s.FontSize(12), tnum)
			}
		})
		hairlineSpaced()
		ui.Text("数据源").Style(s.FontSize(11), s.TextColor(colT2))
		ui.Text(map[bool]string{true: "新浪 · 腾讯 · 雅虎", false: "腾讯 · 新浪"}[sym.IsFuture()]).Style(s.FontSize(12), s.FontWeight(s.Medium))
		ui.Text("指数没有五档盘口;涨跌幅按前收盘价计算,没有数据的字段已隐藏。").Style(s.FontSize(10.5), s.TextColor(colT3), s.MarginTop(6))
	})
}

func hairlineSpaced() {
	ui.Box().Style(s.Width(s.Fill), s.Height(.5), s.Background(colSep), s.MarginY(8))
}

// rangeBar 日内区间条:当前价在最低-最高之间的位置。
func (m *Model) rangeBar(q *ui.Signal[QuoteVM]) {
	pos := func() float32 {
		v := q.Get().Q
		if v.High <= v.Low {
			return 0
		}
		return float32(math.Min(math.Max((v.Price-v.Low)/(v.High-v.Low), 0), 1))
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(5), s.MarginBottom(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.FontSize(10.5), s.TextColor(colT2), tnum).Children(func() {
			ui.Text(func() string { v := q.Get().Q; return fmtPrice(v.Low, v.Decimals()) })
			ui.Spacer()
			ui.Text("日内区间").Style(s.TextColor(colT3))
			ui.Spacer()
			ui.Text(func() string { v := q.Get().Q; return fmtPrice(v.High, v.Decimals()) })
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(11), s.Position(s.Relative)).Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Top(3), s.Left(0), s.Width(s.Fill), s.Height(5), s.Radius(3), s.Background(colChip))
			ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(s.Fill), s.Height(11)).Children(func() {
				ui.Box().Style(s.Grow(func() float32 { return pos() }), s.Basis(0))
				ui.Box().Style(s.Width(11), s.Height(11), s.Radius(6), s.NoShrink(true),
					s.Background(func() s.Color { return m.trendColorOr(q.Get().trend(fPrice), m.UpColor.Get()) }))
				ui.Box().Style(s.Grow(func() float32 { return 1 - pos() }), s.Basis(0))
			})
		})
	})
}

// futureInfo 期货合约信息(替代五档盘口)。
func (m *Model) futureInfo(sym data.Symbol, q *ui.Signal[QuoteVM], st *ui.Signal[core.MinuteState]) {
	panel(func() {
		panelTitle("合约信息", "")
		infoRow("交易所", static(sym.MarketTag()), plainColor)
		infoRow("合约", static(sym.DisplayCode()), plainColor)
		infoRow("昨结算", m.quoteText(q, fPrev), plainColor)
		ui.Show(func() bool { v := q.Get(); return v.OK && v.Q.OpenInterest != nil && *v.Q.OpenInterest > 0 }, func() {
			infoRow("持仓量", func() string {
				if oi := q.Get().Q.OpenInterest; oi != nil {
					return fmtVolume(*oi)
				}
				return "--"
			}, plainColor)
		})
		hairlineSpaced()
		ui.Text("交易时段").Style(s.FontSize(11), s.TextColor(colT2), s.MarginBottom(4))
		ui.Dynamic(func() {
			for _, t := range sessionLines(sym, st) {
				ui.Text(t).Style(s.FontSize(12), tnum)
			}
		})
		hairlineSpaced()
		ui.Text("涨跌幅按昨结算价计算;没有数据的字段已隐藏。免费数据源不提供期货五档盘口。").Style(s.FontSize(10.5), s.TextColor(colT3))
	})
}

// joinNonEmpty 拼接非空字符串。
func joinNonEmpty(sep string, parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}

// maLegend 均线图例文本:「MA5 47.98」,数值随光标所在 K 线变化。
func (m *Model) maLegend(klineSt *ui.Signal[core.KLineState], hoverBar *ui.Signal[int], view *ui.Signal[klineView], period int) func() string {
	return func() string {
		st := klineSt.Get()
		hv := hoverBar.Get()
		if st.Series == nil || len(st.Series.Bars) == 0 {
			return fmt.Sprintf("MA%d", period)
		}
		se := *st.Series
		n := len(se.Bars)
		start, end := view.Get().window(n)
		i := hv
		if i < 0 {
			i = end - start - 1
		}
		idx := start + min(max(i, 0), end-start-1)
		v := se.MovingAverage(period)[idx]
		d := se.Decimals
		if d <= 0 {
			d = se.Symbol.Kind().Decimals()
		}
		if math.IsNaN(v) {
			return fmt.Sprintf("MA%d", period)
		}
		return fmt.Sprintf("MA%d %s", period, fmtPrice(v, d))
	}
}

// klineRangeText 「26-03-02 ~ 26-10-26 · 90/600 · 距最新 34」:可见区的日期范围、根数,以及距最新还有多少根。
func klineRangeText(se data.KLineSeries, start, end int) string {
	if end <= start || end > len(se.Bars) {
		return ""
	}
	short := func(d string) string {
		if len(d) >= 10 {
			return d[2:]
		}
		return d
	}
	txt := fmt.Sprintf("%s ~ %s · %d/%d", short(se.Bars[start].Date), short(se.Bars[end-1].Date), end-start, len(se.Bars))
	if off := len(se.Bars) - end; off > 0 {
		txt += fmt.Sprintf(" · 距最新 %d", off)
	}
	return txt
}

// newKLineNav K 线手势:拖动 / 横向滚动向前翻看,⌘+滚轮 / 双指捏合缩放,双击回到最新。
// 所有变化只改 view,图表内容随之重算;均线按完整历史计算,翻到哪里都连续。
func (m *Model) newKLineNav(klineSt *ui.Signal[core.KLineState], view *ui.Signal[klineView], enabled func() bool) *chartNav {
	total := func() int {
		if st := klineSt.Peek(); st.Series != nil {
			return len(st.Series.Bars)
		}
		return 0
	}
	var dragStart klineView
	var dragMap bool
	return &chartNav{
		enabled: enabled,
		begin:   func(onMap bool) { dragStart, dragMap = view.Peek().clamp(total()), onMap },
		drag: func(dx, w float32) {
			n := total()
			if n == 0 || w <= 0 {
				return
			}
			var bars int
			if dragMap { // 拖总览条:按整段历史的比例移动,向右 = 看更新的
				bars = -int(math.Round(float64(dx / w * float32(n))))
			} else { // 拖图表:向右拖 = 把更早的历史拉出来
				bars = int(math.Round(float64(dx / w * float32(dragStart.Count))))
			}
			view.Set(dragStart.panBars(bars, n))
		},
		scroll: func(dx, w float32) {
			n := total()
			if n == 0 || w <= 0 {
				return
			}
			v := view.Peek().clamp(n)
			view.Set(v.panBars(-int(math.Round(float64(dx/w*float32(v.Count)))), n))
		},
		zoom:  func(factor float64, anchor float32) { view.Set(view.Peek().zoomBy(factor, anchor, total())) },
		reset: func() { view.Set(defaultKLineView(data.KLineVisibleCount)) },
	}
}

// klineOptions K 线第二行:副图指标、复权方式与均线图例。
func (m *Model) klineOptions(sym data.Symbol, mode *ui.Signal[string], klineSt *ui.Signal[core.KLineState], hoverBar *ui.Signal[int], view *ui.Signal[klineView]) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
		segmentedPad([]segOpt{{string(core.KIndVolume), "成交量"}, {string(core.KIndMACD), "MACD"}, {string(core.KIndKDJ), "KDJ"},
			{string(core.KIndRSI), "RSI"}, {string(core.KIndBOLL), "BOLL"}},
			func() string { return string(m.PrefsSig.Get().KInd) },
			func(v string) { m.UpdatePrefs(func(d *core.PrefsData) { d.KInd = core.KIndicator(v) }) }, 8)
		// 复权只对 A 股个股 / ETF 的日周月 K 有意义:分钟线与指数没有复权概念。
		canAdj := func() bool {
			p, isK := modePeriod(mode.Get())
			return isK && !p.IsMinute() && sym.Kind() != data.KindIndex && !sym.IsFuture()
		}
		ui.Show(canAdj, func() {
			segmentedPad([]segOpt{{string(core.KAdjQFQ), "前复权"}, {string(core.KAdjNone), "不复权"}},
				func() string { return string(m.PrefsSig.Get().KAdj) },
				func(v string) { m.UpdatePrefs(func(d *core.PrefsData) { d.KAdj = core.KAdjust(v) }) }, 8)
			// 数据源实际没给复权数据时(例如腾讯不可用、回退到新浪)提示一下。
			ui.Show(func() bool {
				st := klineSt.Get()
				return st.Series != nil && string(m.PrefsSig.Get().KAdj) == string(core.KAdjQFQ) && st.Series.Adjust != data.AdjustQFQ
			}, func() {
				ui.Text("当前数据源未提供复权").Style(s.FontSize(10.5), s.TextColor(colWarn), s.NoWrap(true))
			})
		})
		ui.Spacer()
		for k, period := range klineMAPeriods {
			legend([]s.Color{colWarn, colAccent, colPurple}[k], m.maLegend(klineSt, hoverBar, view, period))
		}
	})
}

// klineControls 图表头里的 K 线控件:缩小 / 放大 / 回到最新。
func (m *Model) klineControls(klineSt *ui.Signal[core.KLineState], view *ui.Signal[klineView]) {
	n := func() int {
		if st := klineSt.Peek(); st.Series != nil {
			return len(st.Series.Bars)
		}
		return 0
	}
	ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		iconBtn("minus", "缩小:一屏显示更多根", nil, func() { view.Set(view.Peek().zoomBy(1.4, .5, n())) }).Style(s.Width(24), s.Height(24))
		iconBtn("plus", "放大:一屏显示更少根", nil, func() { view.Set(view.Peek().zoomBy(0.7, .5, n())) }).Style(s.Width(24), s.Height(24))
		textBtn("回到最新", btnOpt{kind: btnPlain, small: true, disabled: func() bool {
			return view.Get().isDefault(data.KLineVisibleCount)
		}}, func() { view.Set(defaultKLineView(data.KLineVisibleCount)) })
		n := func() int {
			if st := klineSt.Peek(); st.Series != nil {
				return len(st.Series.Bars)
			}
			return 0
		}
		textBtn("全部", btnOpt{kind: btnPlain, small: true, disabled: func() bool {
			return n() == 0 || view.Get().Off == 0 && view.Get().Count >= n()
		}}, func() {
			nn := n()
			if nn > 0 {
				view.Set(klineView{Count: nn, Off: 0}.clamp(nn))
			}
		})
	})
}

// klineRefreshEvery K 线刷新间隔:分钟 K 盘中 10 秒;日 / 周 / 月只有最后一根会变,45 秒足够。
func klineRefreshEvery(p data.KLinePeriod) time.Duration {
	if p.IsMinute() {
		return 10 * time.Second
	}
	return 45 * time.Second
}
