// Package data 是行情数据层:证券模型、分时/K 线模型、多数据源与高可用路由。
// 行情主源为腾讯与新浪;期货/全球指数缺口感用雅虎或 TradingView 兜底(不再使用东方财富接口)。
// 本包不依赖任何界面代码,可直接 go test。
//
// @author ixxxxoooo
package data

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

// ---------------------------------------------------------------------------
// 市场与证券标识
// ---------------------------------------------------------------------------

// Market 交易所/市场。期货与全球指数统一归入 MarketFuture:
// 其 Code 为东财 secid(如 "113.cum"、"101.HG00Y"),大小写敏感。
type Market string

const (
	MarketSH     Market = "sh"
	MarketSZ     Market = "sz"
	MarketBJ     Market = "bj"
	MarketFuture Market = "fu"
)

// Title 市场的中文简称。
func (m Market) Title() string {
	switch m {
	case MarketSH:
		return "沪"
	case MarketSZ:
		return "深"
	case MarketBJ:
		return "京"
	case MarketFuture:
		return "期"
	}
	return string(m)
}

// Kind 证券类别/板块。
type Kind string

const (
	KindMain    Kind = "main"
	KindGem     Kind = "gem"
	KindStar    Kind = "star"
	KindBeijing Kind = "beijing"
	KindETF     Kind = "etf"
	KindIndex   Kind = "index"
	KindFuture  Kind = "future"
)

// Title 板块展示名称。
func (k Kind) Title() string {
	switch k {
	case KindMain:
		return "主板"
	case KindGem:
		return "创业板"
	case KindStar:
		return "科创板"
	case KindBeijing:
		return "北交所"
	case KindETF:
		return "ETF"
	case KindIndex:
		return "指数"
	case KindFuture:
		return "期货"
	}
	return string(k)
}

// Decimals 价格小数位数(ETF/基金 3 位,其余 2 位;期货以行情自带小数位为准,见 Quote.Decimals)。
func (k Kind) Decimals() int {
	if k == KindETF {
		return 3
	}
	return 2
}

// InferKind 根据市场与代码推断类别。
func InferKind(m Market, code string) Kind {
	switch m {
	case MarketSH:
		switch {
		case strings.HasPrefix(code, "000"):
			return KindIndex
		case strings.HasPrefix(code, "688"), strings.HasPrefix(code, "689"):
			return KindStar
		case strings.HasPrefix(code, "5"):
			return KindETF
		}
		return KindMain
	case MarketSZ:
		switch {
		case strings.HasPrefix(code, "399"):
			return KindIndex
		case strings.HasPrefix(code, "30"):
			return KindGem
		case strings.HasPrefix(code, "15"), strings.HasPrefix(code, "16"):
			return KindETF
		}
		return KindMain
	case MarketBJ:
		if strings.HasPrefix(code, "899") {
			return KindIndex
		}
		return KindBeijing
	case MarketFuture:
		// 东财市场号 100 为全球指数(如日经 225),其余为期货合约
		if strings.HasPrefix(code, "100.") {
			return KindIndex
		}
		return KindFuture
	}
	return KindMain
}

// Symbol 证券标识(市场 + 代码),可作为 map 的键。
type Symbol struct {
	Market Market
	Code   string
}

// Full 带市场前缀的完整代码,如 "sh600519";期货为 "fu113.cum"。
func (s Symbol) Full() string { return string(s.Market) + s.Code }

// Kind 类别。
func (s Symbol) Kind() Kind { return InferKind(s.Market, s.Code) }

// IsFuture 是否为期货/全球指数类标的。
func (s Symbol) IsFuture() bool { return s.Market == MarketFuture }

// EastmoneySecid 东财 secid,如 "1.600519"(沪为 1,深/京为 0);期货的 Code 本身就是 secid。
func (s Symbol) EastmoneySecid() string {
	switch s.Market {
	case MarketSH:
		return "1." + s.Code
	case MarketSZ, MarketBJ:
		return "0." + s.Code
	}
	return s.Code
}

// DisplayCode 界面展示用代码:期货去掉东财市场号,如 "113.cum" -> "cum"。
func (s Symbol) DisplayCode() string {
	if s.IsFuture() {
		if i := strings.Index(s.Code, "."); i >= 0 {
			return s.Code[i+1:]
		}
	}
	return s.Code
}

// MarketTag 界面展示用市场/交易所名称:A 股为 SH/SZ/BJ,期货为上期所、COMEX 等。
func (s Symbol) MarketTag() string {
	if s.IsFuture() {
		return FuturesExchangeName(s.Code)
	}
	return strings.ToUpper(string(s.Market))
}

// ParseSymbol 由完整代码构造,如 "sh600519" 或 "fu113.cum";格式不合法返回 false。
func ParseSymbol(full string) (Symbol, bool) {
	raw := strings.TrimSpace(full)
	// 期货:"fu" + 东财 secid(市场号.代码,代码大小写敏感)
	if strings.HasPrefix(raw, "fu") && len(raw) > 5 {
		secid := raw[2:]
		parts := strings.Split(secid, ".")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" || !allDigits(parts[0]) {
			return Symbol{}, false
		}
		return Symbol{MarketFuture, secid}, true
	}
	text := strings.ToLower(raw)
	if len(text) != 8 {
		return Symbol{}, false
	}
	m := Market(text[:2])
	if m != MarketSH && m != MarketSZ && m != MarketBJ {
		return Symbol{}, false
	}
	code := text[2:]
	if !allDigits(code) {
		return Symbol{}, false
	}
	return Symbol{m, code}, true
}

// ResolveCode 由纯 6 位数字代码按号段识别市场:
// 6/5/9/7 开头为沪市,0/2/3/1 开头为深市,4/8 及 92 开头为北交所。
// 注意:指数(如 000001)与同号个股冲突,必须经搜索结果的市场前缀确定,此处按个股识别。
func ResolveCode(code string) (Symbol, bool) {
	text := strings.TrimSpace(code)
	if len(text) != 6 || !allDigits(text) {
		return Symbol{}, false
	}
	if strings.HasPrefix(text, "92") {
		return Symbol{MarketBJ, text}, true
	}
	switch text[0] {
	case '6', '5', '9', '7':
		return Symbol{MarketSH, text}, true
	case '0', '2', '3', '1':
		return Symbol{MarketSZ, text}, true
	case '4', '8':
		return Symbol{MarketBJ, text}, true
	}
	return Symbol{}, false
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// 实时行情
// ---------------------------------------------------------------------------

// Trend 涨跌方向。
type Trend int

const (
	TrendFlat Trend = iota
	TrendUp
	TrendDown
)

// PriceLevel 盘口档位(价格 + 挂单量,单位:手)。
type PriceLevel struct {
	Price  float64
	Volume float64
}

// Quote 实时行情快照。
type Quote struct {
	Symbol    Symbol
	Name      string
	Price     float64
	PrevClose float64
	Open      float64
	High      float64
	Low       float64
	// Volume 成交量(手)。
	Volume float64
	// Amount 成交额(元)。
	Amount float64
	// Turnover 换手率(%),nil 表示无数据。
	Turnover *float64
	// Bids / Asks 买一至买五、卖一至卖五。
	Bids []PriceLevel
	Asks []PriceLevel
	// Time 行情时间(数据源提供,零值表示未知)。
	Time time.Time
	// Source 数据来源。
	Source ProviderID
	// OpenInterest 持仓量(手),仅期货有值,nil 表示无。
	OpenInterest *float64
	// DecimalsHint 价格小数位数(期货按品种报价精度);nil 时按证券类别取默认值。
	DecimalsHint *int
}

// Change 涨跌额。
func (q Quote) Change() float64 { return q.Price - q.PrevClose }

// ChangePercent 涨跌幅(%),由现价与昨收自行计算,避免依赖数据源口径。
func (q Quote) ChangePercent() float64 {
	if q.PrevClose > 0 {
		return (q.Price - q.PrevClose) / q.PrevClose * 100
	}
	return 0
}

// Decimals 价格小数位数。
func (q Quote) Decimals() int {
	if q.DecimalsHint != nil {
		return *q.DecimalsHint
	}
	return q.Symbol.Kind().Decimals()
}

// Trend 涨跌方向(按 0.5 个最小价位容差判断平盘)。
func (q Quote) Trend() Trend {
	eps := math.Pow(10, -float64(q.Decimals())) / 2
	switch c := q.Change(); {
	case c > eps:
		return TrendUp
	case c < -eps:
		return TrendDown
	}
	return TrendFlat
}

// IsValid 数据是否可用:昨收必须大于 0、价格不能为负且为有限数。
func (q Quote) IsValid() bool {
	return q.PrevClose > 0 && q.Price >= 0 &&
		!math.IsNaN(q.Price) && !math.IsInf(q.Price, 0) &&
		!math.IsNaN(q.PrevClose) && !math.IsInf(q.PrevClose, 0)
}

// ---------------------------------------------------------------------------
// 分时
// ---------------------------------------------------------------------------

// MinuteBar 分时单点(按分钟)。
type MinuteBar struct {
	// Index 交易分钟序号(沿 MinuteAxis 累计):A 股 9:30 为 0,11:30 为 120,15:00 为 240。
	Index int
	Price float64
	// Volume 该分钟成交量(手)。
	Volume float64
	// AvgPrice 均价,nil 表示无(指数无均价)。
	AvgPrice *float64
}

// AShareMinuteIndex 把时分映射为 A 股分时序号;盘前、午休返回 false。
func AShareMinuteIndex(hour, minute int) (int, bool) {
	t := hour*60 + minute
	switch {
	case t < 570:
		return 0, false
	case t <= 690:
		return t - 570, true
	case t < 780:
		return 0, false
	}
	idx := t - 780 + 120
	if idx > 240 {
		idx = 240
	}
	return idx, true
}

// Segment 单个交易时段;分钟数自「时间轴零点」起算,夜盘跨零点时可超过 1440。
type Segment struct{ Start, End int }

// Length 时段分钟数。
func (s Segment) Length() int { return s.End - s.Start }

// MinuteAxis 分时横轴:由若干连续交易时段首尾相接而成,序号即累计交易分钟数。
// A 股为 9:30-11:30 + 13:00-15:00 共 240 分钟;期货含夜盘,时段由交易所/品种决定。
type MinuteAxis struct{ Segments []Segment }

// AShareAxis A 股标准时间轴。
var AShareAxis = MinuteAxis{Segments: []Segment{{570, 690}, {780, 900}}}

// IsAShare 是否为 A 股标准时间轴。
func (a MinuteAxis) IsAShare() bool {
	if len(a.Segments) != 2 {
		return false
	}
	return a.Segments[0] == AShareAxis.Segments[0] && a.Segments[1] == AShareAxis.Segments[1]
}

// Total 总交易分钟数(图表横轴上限),至少为 1。
func (a MinuteAxis) Total() int {
	t := 0
	for _, s := range a.Segments {
		t += s.Length()
	}
	if t < 1 {
		return 1
	}
	return t
}

// IndexForMinute 把时间轴上的绝对分钟映射为序号;不在任何交易时段内返回 false(终点含在内)。
func (a MinuteAxis) IndexForMinute(minute int) (int, bool) {
	offset := 0
	for _, s := range a.Segments {
		if minute >= s.Start && minute <= s.End {
			return offset + (minute - s.Start), true
		}
		offset += s.Length()
	}
	return 0, false
}

// Label 序号对应的时间文本(HH:mm)。
func (a MinuteAxis) Label(index int) string {
	offset := 0
	for _, s := range a.Segments {
		if index <= offset+s.Length() {
			d := index - offset
			if d < 0 {
				d = 0
			}
			return clock(s.Start + d)
		}
		offset += s.Length()
	}
	if n := len(a.Segments); n > 0 {
		return clock(a.Segments[n-1].End)
	}
	return clock(0)
}

// SessionTexts 各交易时段文本,如 "21:00 - 01:00"。
func (a MinuteAxis) SessionTexts() []string {
	out := make([]string, 0, len(a.Segments))
	for _, s := range a.Segments {
		out = append(out, clock(s.Start)+" - "+clock(s.End))
	}
	return out
}

// TickIndices 横轴刻度序号:各时段边界,长时段内部每 6 小时补一个;过密的刻度会被剔除。
func (a MinuteAxis) TickIndices() []int {
	if a.IsAShare() {
		return []int{0, 60, 120, 180, 240}
	}
	total := a.Total()
	set := map[int]bool{}
	offset := 0
	for _, s := range a.Segments {
		set[offset] = true
		if s.Length() > 420 {
			for inner := offset + 360; inner < offset+s.Length()-120; inner += 360 {
				set[inner] = true
			}
		}
		offset += s.Length()
		set[offset] = true
	}
	sorted := make([]int, 0, len(set))
	for t := range set {
		sorted = append(sorted, t)
	}
	for i := 1; i < len(sorted); i++ { // 数据量极小,插入排序即可
		for j := i; j > 0 && sorted[j-1] > sorted[j]; j-- {
			sorted[j-1], sorted[j] = sorted[j], sorted[j-1]
		}
	}
	minGap := float64(total) * 0.17
	var result []int
	for _, t := range sorted {
		if n := len(result); n > 0 && float64(t-result[n-1]) < minGap {
			// 保留末尾刻度,优先剔除前一个
			if t == total {
				result = result[:n-1]
			} else {
				continue
			}
		}
		result = append(result, t)
	}
	return result
}

// TickLabel 刻度文本:时段交界处同时给出收盘与开盘时间,如 "11:30/13:00"。
func (a MinuteAxis) TickLabel(index int) string {
	var times []string
	offset := 0
	for _, s := range a.Segments {
		if offset+s.Length() == index {
			times = append(times, clock(s.End))
		}
		if offset == index {
			times = append(times, clock(s.Start))
		}
		offset += s.Length()
	}
	var uniq []string
	for _, t := range times {
		dup := false
		for _, u := range uniq {
			if u == t {
				dup = true
			}
		}
		if !dup {
			uniq = append(uniq, t)
		}
	}
	if len(uniq) == 0 {
		return a.Label(index)
	}
	return strings.Join(uniq, "/")
}

func clock(minute int) string {
	m := ((minute % 1440) + 1440) % 1440
	return pad2(m/60) + ":" + pad2(m%60)
}

func pad2(n int) string {
	if n < 10 {
		return "0" + string(rune('0'+n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

// MinuteSeries 当日分时序列。
type MinuteSeries struct {
	Symbol Symbol
	// PrevClose 昨收(期货为昨结算),分时图中轴与涨跌基准。
	PrevClose float64
	// Date 交易日,格式 yyyyMMdd(可能为空)。
	Date   string
	Bars   []MinuteBar
	Source ProviderID
	// Axis 横轴;零值(无时段)按 A 股处理,请用 AxisOrDefault。
	Axis MinuteAxis
	// DecimalsHint 价格小数位数(期货按品种精度);nil 按证券类别默认。
	DecimalsHint *int
}

// AxisOrDefault 横轴;未设置时为 A 股时间轴。
func (m MinuteSeries) AxisOrDefault() MinuteAxis {
	if len(m.Axis.Segments) == 0 {
		return AShareAxis
	}
	return m.Axis
}

// Decimals 展示用小数位数。
func (m MinuteSeries) Decimals() int {
	if m.DecimalsHint != nil {
		return *m.DecimalsHint
	}
	return m.Symbol.Kind().Decimals()
}

// LastPrice 最新价;没有数据返回 false。
func (m MinuteSeries) LastPrice() (float64, bool) {
	if len(m.Bars) == 0 {
		return 0, false
	}
	return m.Bars[len(m.Bars)-1].Price, true
}

// LastIndex 最后一根分时的序号,无数据为 -1。
func (m MinuteSeries) LastIndex() int {
	if len(m.Bars) == 0 {
		return -1
	}
	return m.Bars[len(m.Bars)-1].Index
}

// IsComplete A 股分时完整性:数据日期是今天且已过 9:40 时,最后一根分时不应落后当前交易分钟太多。
// 用于识别「只返回了一部分」的数据源响应;期货/全球指数与非当日数据一律视为完整。
func (m MinuteSeries) IsComplete(now time.Time) bool {
	if m.Symbol.IsFuture() || m.Date == "" || m.Date != chinatime.StripDash(chinatime.DayString(now)) {
		return true
	}
	minute := chinatime.MinuteOfDay(now)
	if chinatime.IsWeekend(now) || minute < 9*60+40 {
		return true
	}
	var expected int
	switch {
	case minute >= 900:
		expected = 240
	case minute <= 690:
		expected = minute - 570
	case minute < 780:
		expected = 120
	default:
		expected = minute - 780 + 120
	}
	return m.LastIndex() >= expected-10
}

// ---------------------------------------------------------------------------
// K 线
// ---------------------------------------------------------------------------

const (
	// KLineFetchCount 每次拉取的 K 线根数:一屏只显示几十根,其余留给「向前翻看」,
	// 同时保证均线从可见区的首根起就有值。
	KLineFetchCount = 600
	// KLineVisibleCount 图表默认一屏展示的根数(可缩放 20–300 根)。
	KLineVisibleCount = 90
)

// KLinePeriod K 线周期。
type KLinePeriod string

const (
	PeriodDay   KLinePeriod = "day"
	PeriodWeek  KLinePeriod = "week"
	PeriodMonth KLinePeriod = "month"
	// 分钟 K 线:目前仅 A 股个股 / ETF / 指数(新浪源)支持。
	PeriodM5  KLinePeriod = "m5"
	PeriodM15 KLinePeriod = "m15"
	PeriodM30 KLinePeriod = "m30"
	PeriodM60 KLinePeriod = "m60"
)

// AllPeriods 全部周期(界面顺序):分钟 → 日 → 周 → 月。
var AllPeriods = []KLinePeriod{PeriodM5, PeriodM15, PeriodM30, PeriodM60, PeriodDay, PeriodWeek, PeriodMonth}

// IsMinute 是否分钟周期。
func (p KLinePeriod) IsMinute() bool { return p.MinuteScale() > 0 }

// MinuteScale 分钟周期的分钟数(5/15/30/60);非分钟周期返回 0。
func (p KLinePeriod) MinuteScale() int {
	switch p {
	case PeriodM5:
		return 5
	case PeriodM15:
		return 15
	case PeriodM30:
		return 30
	case PeriodM60:
		return 60
	}
	return 0
}

// Title 界面标题。
func (p KLinePeriod) Title() string {
	switch p {
	case PeriodWeek:
		return "周K"
	case PeriodMonth:
		return "月K"
	case PeriodM5:
		return "5分"
	case PeriodM15:
		return "15分"
	case PeriodM30:
		return "30分"
	case PeriodM60:
		return "60分"
	}
	return "日K"
}

// SupportsMinuteKLine 该标的是否有分钟 K 线数据(A 股个股 / ETF / 指数;期货与全球指数暂无)。
func SupportsMinuteKLine(sym Symbol) bool { return !sym.IsFuture() }

// KLineAdjust 复权方式。
type KLineAdjust string

const (
	AdjustNone KLineAdjust = "none" // 不复权
	AdjustQFQ  KLineAdjust = "qfq"  // 前复权
)

type adjustCtxKey struct{}

// WithKLineAdjust 在 ctx 里携带期望的复权方式,供数据源读取(不改动 Router 接口)。
func WithKLineAdjust(ctx context.Context, adj KLineAdjust) context.Context {
	return context.WithValue(ctx, adjustCtxKey{}, adj)
}

// KLineAdjustFrom 读取 ctx 里的复权方式;未设置时返回前复权(沿用此前的行为)。
func KLineAdjustFrom(ctx context.Context) KLineAdjust {
	if v, ok := ctx.Value(adjustCtxKey{}).(KLineAdjust); ok && v != "" {
		return v
	}
	return AdjustQFQ
}

// EastmoneyKlt 东财 klt 参数。
func (p KLinePeriod) EastmoneyKlt() int {
	switch p {
	case PeriodWeek:
		return 102
	case PeriodMonth:
		return 103
	}
	return 101
}

// TencentKey 腾讯 K 线周期参数。
func (p KLinePeriod) TencentKey() string { return string(p) }

// KLineBar 单根 K 线。
type KLineBar struct {
	// Date 交易日(周/月 K 为该周期最后一个交易日),格式 yyyy-MM-dd;分钟 K 为 yyyy-MM-dd HH:mm(周期结束时刻)。
	Date   string
	Open   float64
	Close  float64
	High   float64
	Low    float64
	Volume float64 // 成交量(手),无数据为 0
	Amount float64 // 成交额(元),无数据为 0
}

// IsUp 收盘不低于开盘记为上涨。
func (b KLineBar) IsUp() bool { return b.Close >= b.Open }

// KLineSeries K 线序列(按日期升序)。
type KLineSeries struct {
	Symbol Symbol
	Period KLinePeriod
	Bars   []KLineBar
	Source ProviderID
	// Decimals 价格小数位(东财随响应给出,其余按品种类别)。
	Decimals int
	// Adjust 数据实际的复权方式(新浪等源不提供复权,可能与请求不同);空等同不复权。
	Adjust KLineAdjust
}

// MovingAverage 简单移动平均:前 n-1 根为 NaN;n<=0 时全为 NaN。
func (k KLineSeries) MovingAverage(n int) []float64 {
	out := make([]float64, len(k.Bars))
	sum := 0.0
	for i, b := range k.Bars {
		if n <= 0 {
			out[i] = math.NaN()
			continue
		}
		sum += b.Close
		if i >= n {
			sum -= k.Bars[i-n].Close
		}
		if i >= n-1 {
			out[i] = sum / float64(n)
		} else {
			out[i] = math.NaN()
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// 搜索
// ---------------------------------------------------------------------------

// SearchResult 搜索联想结果。
type SearchResult struct {
	Symbol Symbol
	Name   string
	Pinyin string
}

// Kind 类别。
func (r SearchResult) Kind() Kind { return r.Symbol.Kind() }
