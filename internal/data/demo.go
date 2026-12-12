package data

import (
	"context"
	"hash/fnv"
	"math"
	"math/rand"
	"strings"
	"sync/atomic"
	"time"
)

// DemoRouter 是离线演示用的路由:对任意标的生成确定性的行情、分时与 K 线。
// 用途:界面单元测试、截图对照原型、TRENDDASH_DEMO=1 离线演示;不会发起任何网络请求。
type DemoRouter struct {
	// Now 返回「当前时间」;为空用 time.Now。测试里固定下来,保证截图稳定。
	Now func() time.Time
	// Tick 每调用一次 Quotes 递增,使价格产生微小波动(演示闪色)。
	tick atomic.Int64
}

// NewDemoRouter 创建离线演示路由。
func NewDemoRouter() *DemoRouter { return &DemoRouter{} }

var demoNames = map[string]string{
	"sh600519": "贵州茅台", "sh000001": "上证指数", "sz399001": "深证成指", "sz399006": "创业板指",
	"sh000300": "沪深300", "sh588170": "科创半导体", "sz300750": "宁德时代", "sh601318": "中国平安",
	"sz000858": "五粮液", "sh510300": "沪深300ETF",
}

func demoSeed(key string) *rand.Rand {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	return rand.New(rand.NewSource(int64(h.Sum64() & 0x7fffffffffffffff)))
}

func (d *DemoRouter) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

// demoBase 由代码得出基准价与小数位数。
func demoBase(sym Symbol) (prev float64, dec int) {
	r := demoSeed("base:" + sym.Full())
	switch {
	case sym.Kind() == KindIndex:
		return math.Round((2000+r.Float64()*30000)*100) / 100, 2
	case sym.Kind() == KindFuture:
		return math.Round((500+r.Float64()*9000)*100) / 100, 2
	case sym.Kind() == KindETF:
		return math.Round((0.5+r.Float64()*4)*1000) / 1000, 3
	}
	return math.Round((8+r.Float64()*300)*100) / 100, 2
}

func demoAxis(sym Symbol) MinuteAxis {
	if sym.IsFuture() {
		return futuresDomesticAxis(26*60 + 30)
	}
	return AShareAxis
}

// demoMinute 生成当日分时:从开盘随机游走到「现在」(最多画满全天)。
func (d *DemoRouter) demoMinute(sym Symbol) MinuteSeries {
	prev, dec := demoBase(sym)
	axis := demoAxis(sym)
	r := demoSeed("min:" + sym.Full())
	total := axis.Total()
	upto := total
	if !sym.IsFuture() {
		// A 股:按当前时间截断,休市时画满。
		if idx, ok := AShareMinuteIndex(d.now().Hour(), d.now().Minute()); ok && d.now().Weekday() != time.Saturday && d.now().Weekday() != time.Sunday {
			upto = idx
		}
	}
	price := prev * (1 + (r.Float64()-0.5)*0.01)
	var bars []MinuteBar
	var sum, cnt float64
	for i := 0; i <= upto && i <= total; i++ {
		price += prev * (r.Float64() - 0.495) * 0.0016
		sum += price
		cnt++
		avg := sum / cnt
		bar := MinuteBar{Index: i, Price: round(price, dec), Volume: math.Round(50 + r.Float64()*900)}
		if sym.Kind() != KindIndex {
			bar.AvgPrice = ptr(round(avg, dec))
		}
		bars = append(bars, bar)
	}
	return MinuteSeries{Symbol: sym, PrevClose: prev, Bars: bars, Source: ProviderTencent, Axis: axis, DecimalsHint: &dec}
}

func round(v float64, dec int) float64 {
	p := math.Pow(10, float64(dec))
	return math.Round(v*p) / p
}

func ptr[T any](v T) *T { return &v }

// Quotes 实现 Router。
func (d *DemoRouter) Quotes(_ context.Context, symbols []Symbol) (Routed[[]Quote], error) {
	tick := d.tick.Add(1)
	out := make([]Quote, 0, len(symbols))
	for _, sym := range symbols {
		se := d.demoMinute(sym)
		last, _ := se.LastPrice()
		hi, lo, open := last, last, last
		if len(se.Bars) > 0 {
			open = se.Bars[0].Price
		}
		for _, b := range se.Bars {
			hi, lo = math.Max(hi, b.Price), math.Min(lo, b.Price)
		}
		// 让价格随调用次数轻微波动,用于演示闪色。
		jitter := math.Sin(float64(tick)+float64(len(sym.Code))) * se.PrevClose * 0.0004
		price := round(last+jitter, *se.DecimalsHint)
		r := demoSeed("q:" + sym.Full())
		name := demoNames[sym.Full()]
		if name == "" {
			name = strings.ToUpper(sym.DisplayCode())
		}
		q := Quote{
			Symbol: sym, Name: name, Price: price, PrevClose: se.PrevClose, Open: open, High: math.Max(hi, price), Low: math.Min(lo, price),
			Volume: math.Round(100000 + r.Float64()*9000000), Amount: math.Round((1 + r.Float64()*80) * 1e8),
			Time: d.now(), Source: ProviderTencent, DecimalsHint: se.DecimalsHint,
		}
		if !sym.IsFuture() {
			q.Turnover = ptr(round(0.1+r.Float64()*3, 2))
		}
		if sym.Kind() == KindFuture {
			q.OpenInterest = ptr(math.Round(20000 + r.Float64()*300000))
		}
		if k := sym.Kind(); k == KindMain || k == KindGem || k == KindStar || k == KindBeijing || k == KindETF {
			step := math.Pow(10, -float64(*se.DecimalsHint))
			for i := 1; i <= 5; i++ {
				q.Asks = append(q.Asks, PriceLevel{Price: round(price+step*float64(i), *se.DecimalsHint), Volume: math.Round(1 + r.Float64()*300)})
				q.Bids = append(q.Bids, PriceLevel{Price: round(price-step*float64(i), *se.DecimalsHint), Volume: math.Round(1 + r.Float64()*300)})
			}
		}
		out = append(out, q)
	}
	return Routed[[]Quote]{Value: out, Provider: ProviderTencent, Latency: 40 * time.Millisecond}, nil
}

// Minute 实现 Router。
func (d *DemoRouter) Minute(_ context.Context, sym Symbol) (Routed[MinuteSeries], error) {
	return Routed[MinuteSeries]{Value: d.demoMinute(sym), Provider: ProviderTencent, Latency: 50 * time.Millisecond}, nil
}

// KLine 实现 Router:生成 250 根随机游走 K 线。
func (d *DemoRouter) KLine(ctx context.Context, sym Symbol, period KLinePeriod) (Routed[KLineSeries], error) {
	prev, dec := demoBase(sym)
	r := demoSeed("k:" + sym.Full() + string(period))
	price := prev * (0.8 + r.Float64()*0.3)
	step := map[KLinePeriod]time.Duration{PeriodDay: 24 * time.Hour, PeriodWeek: 7 * 24 * time.Hour, PeriodMonth: 30 * 24 * time.Hour}[period]
	layout := "2006-01-02"
	if m := period.MinuteScale(); m > 0 {
		step, layout = time.Duration(m)*time.Minute, "2006-01-02 15:04"
	}
	if step == 0 {
		step = 24 * time.Hour
	}
	day := d.now().Add(-step * KLineFetchCount)
	var bars []KLineBar
	for i := 0; i < KLineFetchCount; i++ {
		day = day.Add(step)
		open := price
		price += prev * (r.Float64() - 0.48) * 0.02
		hi := math.Max(open, price) + prev*r.Float64()*0.006
		lo := math.Min(open, price) - prev*r.Float64()*0.006
		bars = append(bars, KLineBar{
			Date: day.Format(layout), Open: round(open, dec), Close: round(price, dec), High: round(hi, dec), Low: round(lo, dec),
			Volume: math.Round(50000 + r.Float64()*900000), Amount: math.Round((1 + r.Float64()*50) * 1e8),
		})
	}
	return Routed[KLineSeries]{Value: KLineSeries{Symbol: sym, Period: period, Bars: bars, Source: ProviderTencent, Decimals: dec, Adjust: KLineAdjustFrom(ctx)}, Provider: ProviderTencent}, nil
}

var demoCatalog = []SearchResult{
	{Symbol: Symbol{MarketSH, "600519"}, Name: "贵州茅台", Pinyin: "gzmt"},
	{Symbol: Symbol{MarketSZ, "000858"}, Name: "五粮液", Pinyin: "wly"},
	{Symbol: Symbol{MarketSZ, "300750"}, Name: "宁德时代", Pinyin: "ndsd"},
	{Symbol: Symbol{MarketSH, "601318"}, Name: "中国平安", Pinyin: "zgpa"},
	{Symbol: Symbol{MarketSH, "510300"}, Name: "沪深300ETF", Pinyin: "hs300etf"},
	{Symbol: Symbol{MarketSH, "000001"}, Name: "上证指数", Pinyin: "szzs"},
}

// Search 实现 Router:在内置小目录里按名称/代码/拼音匹配。
func (d *DemoRouter) Search(_ context.Context, keyword string) (Routed[[]SearchResult], error) {
	k := strings.ToLower(strings.TrimSpace(keyword))
	var out []SearchResult
	for _, r := range demoCatalog {
		if strings.Contains(strings.ToLower(r.Name), k) || strings.Contains(r.Symbol.Code, k) || strings.Contains(r.Pinyin, k) {
			out = append(out, r)
		}
	}
	return Routed[[]SearchResult]{Value: out, Provider: ProviderTencent}, nil
}

// SearchFutures 实现 Router:走本地品种目录。
func (d *DemoRouter) SearchFutures(_ context.Context, keyword string) (Routed[[]SearchResult], error) {
	return Routed[[]SearchResult]{Value: SearchFuturesCatalog(keyword), Provider: ProviderSina}, nil
}

// Statuses 实现 Router:腾讯为主,新浪为辅。
func (d *DemoRouter) Statuses() []ProviderStatus {
	now := d.now()
	return []ProviderStatus{
		{ID: ProviderTencent, EWMALatency: 62 * time.Millisecond, SuccessRate: 0.998, Breaker: BreakerClosed, LastSuccess: now, TotalRequest: 1204},
		{ID: ProviderSina, EWMALatency: 118 * time.Millisecond, SuccessRate: 0.97, Breaker: BreakerClosed, LastSuccess: now, TotalRequest: 310},
		{ID: ProviderYahoo, EWMALatency: 410 * time.Millisecond, SuccessRate: 0.0, Breaker: BreakerOpen, LastError: "HTTP 状态异常: 429", TotalRequest: 12},
		{ID: ProviderTradingView, EWMALatency: 820 * time.Millisecond, SuccessRate: 0.95, Breaker: BreakerClosed, LastSuccess: now, TotalRequest: 44},
	}
}

var _ Router = (*DemoRouter)(nil)
