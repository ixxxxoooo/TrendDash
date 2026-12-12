package market

import (
	"sort"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// DailyBarsReader 读取本地日线(由 history 等实现,避免 market 依赖 gui)。
type DailyBarsReader interface {
	DailyBars(sym data.Symbol) ([]data.KLineBar, bool)
}

// TurnoverParams 两市成交对比入参。
type TurnoverParams struct {
	TodayYi   float64 // 今日累计成交额,亿元(腾讯指数或分板块合计)
	Intraday  bool    // 盘中:今日 K 未完成
	TodayDate string  // yyyy-MM-dd,空则不算「今日」柱
	IncludeBJ bool    // 是否尝试北证 50
}

// TurnoverTag 放量 / 缩量 / 平量。
type TurnoverTag int

const (
	TurnoverFlat TurnoverTag = iota
	TurnoverExpand
	TurnoverShrink
)

func (t TurnoverTag) String() string {
	switch t {
	case TurnoverExpand:
		return "放量"
	case TurnoverShrink:
		return "缩量"
	default:
		return "平量"
	}
}

// TurnoverBar 近 5 日 + 今日小柱。
type TurnoverBar struct {
	Label string
	Value float64 // 与 Today 同单位
	Today bool
}

// TurnoverInsight 两市成交对比结果。
type TurnoverInsight struct {
	MetricName string // 「两市成交额」或「两市成交量」
	ScopeNote  string // 如「沪 + 深 + 北」或「沪深」
	Today      float64
	UseVolume  bool
	HasCompare bool
	VsPrevPct  float64
	VsPrevYi   float64 // 较昨日差额,亿元(成交量时为万手量级原值)
	VsAvg5Pct  float64
	Tag        TurnoverTag
	Intraday   bool
	Bars5      []TurnoverBar
	Estimated  bool // 历史成交额由成交量折算(指数日 K 没有成交额)
}

var turnoverIndexIDs = []struct {
	id     string
	needBJ bool
}{
	{"sh000001", false},
	{"sz399001", false},
	{"bj899050", true},
}

// TurnoverInsight 根据指数日 K 汇总计算放量缩量;无历史时 HasCompare=false。
func (s *Service) TurnoverInsight(reader DailyBarsReader, p TurnoverParams) TurnoverInsight {
	if reader == nil {
		return TurnoverInsight{Today: p.TodayYi, Intraday: p.Intraday, MetricName: "两市成交额", ScopeNote: "沪深京"}
	}
	return computeTurnover(reader, p)
}

func computeTurnover(reader DailyBarsReader, p TurnoverParams) TurnoverInsight {
	out := TurnoverInsight{
		Today:      p.TodayYi,
		Intraday:   p.Intraday,
		MetricName: "两市成交额",
		ScopeNote:  "沪深",
	}
	includeBJ := p.IncludeBJ
	series, useVol, scope := mergeIndexDaily(reader, includeBJ)
	if scope != "" {
		out.ScopeNote = scope
	}
	if len(series) == 0 {
		return out
	}
	out.UseVolume = useVol
	if useVol {
		out.MetricName = "两市成交量"
	}
	// 历史序列单位:成交额为亿元,成交量为手(展示时再换算)。
	today := p.TodayDate
	if today == "" || useVol {
		// 成交量模式:腾讯日 K 里最后一根就是「当前这一天」(盘中是未完成的当日 K,收盘后 / 休市日是最近一个交易日)。
		today = series[len(series)-1].date
	}
	prevFull, hist5 := pickPrevAndHist5(series, today)
	if prevFull <= 0 || len(hist5) == 0 {
		return out
	}
	todayVal := p.TodayYi
	if useVol {
		todayVal = 0
		if last := series[len(series)-1]; last.date == today {
			todayVal = last.value
		}
	}
	if todayVal <= 0 {
		return out
	}
	avg5 := 0.0
	for _, h := range hist5 {
		avg5 += h
	}
	avg5 /= float64(len(hist5))
	out.HasCompare = true
	out.VsPrevYi = todayVal - prevFull
	if prevFull > 0 {
		out.VsPrevPct = out.VsPrevYi / prevFull * 100
	}
	if avg5 > 0 {
		out.VsAvg5Pct = (todayVal/avg5 - 1) * 100
	}
	out.Tag = classifyTurnover(out.VsPrevPct, out.VsAvg5Pct)
	out.Bars5 = buildBars5(hist5, todayVal, today)
	// 指数日 K 只有成交量没有成交额:已知今日成交额时,用「今日成交额 / 今日成交量」把历史成交量折算成成交额,
	// 这样界面始终显示「两市成交额(亿)」,放量 / 缩量的百分比则来自成交量之比(与成交额之比基本一致)。
	if useVol && p.TodayYi > 0 {
		scale := p.TodayYi / todayVal
		out.UseVolume = false
		out.Estimated = true
		out.MetricName = "两市成交额"
		out.Today = p.TodayYi
		out.VsPrevYi = p.TodayYi - prevFull*scale
		for i := range out.Bars5 {
			out.Bars5[i].Value *= scale
		}
	}
	return out
}

type dayVal struct {
	date  string
	value float64
}

func mergeIndexDaily(reader DailyBarsReader, tryBJ bool) ([]dayVal, bool, string) {
	byDate := map[string]float64{}
	useVol := false
	useAmt := false
	scopeBJ := false
	for _, ent := range turnoverIndexIDs {
		if ent.needBJ && !tryBJ {
			continue
		}
		sym, ok := data.ParseSymbol(ent.id)
		if !ok {
			continue
		}
		bars, ok := reader.DailyBars(sym)
		if !ok || len(bars) == 0 {
			if ent.needBJ {
				continue
			}
			// 沪深任一缺失仍可部分计算
		}
		got := false
		for _, b := range bars {
			amt := b.Amount / 1e8 // 元 → 亿元
			if amt > 0 {
				useAmt = true
				byDate[b.Date] += amt
				got = true
			} else if b.Volume > 0 {
				byDate[b.Date] += b.Volume
				got = true
			}
		}
		if got && ent.needBJ {
			scopeBJ = true
		}
	}
	if !useAmt {
		useVol = true
		for k, v := range byDate {
			if v > 0 && v < 1e6 {
				// 已是手
				byDate[k] = v
			}
		}
	} else {
		useVol = false
	}
	if len(byDate) == 0 {
		return nil, useVol, ""
	}
	dates := make([]string, 0, len(byDate))
	for d := range byDate {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	series := make([]dayVal, len(dates))
	for i, d := range dates {
		series[i] = dayVal{date: d, value: byDate[d]}
	}
	scope := "沪深"
	if scopeBJ && tryBJ {
		scope = "沪 + 深 + 北"
	}
	return series, useVol, scope
}

func pickPrevAndHist5(series []dayVal, today string) (prev float64, hist5 []float64) {
	var before []dayVal
	for _, d := range series {
		if d.date < today {
			before = append(before, d)
		}
	}
	if len(before) == 0 {
		return 0, nil
	}
	prev = before[len(before)-1].value
	start := len(before) - 5
	if start < 0 {
		start = 0
	}
	for _, d := range before[start:] {
		hist5 = append(hist5, d.value)
	}
	return prev, hist5
}

func classifyTurnover(vsPrev, vsAvg float64) TurnoverTag {
	if vsPrev > 5 && vsAvg > 8 {
		return TurnoverExpand
	}
	if vsPrev < -5 && vsAvg < -8 {
		return TurnoverShrink
	}
	return TurnoverFlat
}

func buildBars5(hist5 []float64, today float64, todayLabel string) []TurnoverBar {
	out := make([]TurnoverBar, 0, len(hist5)+1)
	// hist5 本身就是从旧到新,柱子按时间从左到右排列,最右是今日。
	for _, v := range hist5 {
		out = append(out, TurnoverBar{Label: " ", Value: v})
	}
	out = append(out, TurnoverBar{Label: "今日", Value: today, Today: true})
	_ = todayLabel
	return out
}

// TurnoverUpdatedAt 占位,便于 ModuleResult 时间戳。
func TurnoverUpdatedAt(_ time.Time) time.Time { return time.Time{} }
