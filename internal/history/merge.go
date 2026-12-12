package history

import (
	"sort"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// MergeBars 按 Date 合并 K 线:新值覆盖旧值,升序去重。
func MergeBars(old, fresh []data.KLineBar) []data.KLineBar {
	if len(fresh) == 0 {
		out := append([]data.KLineBar(nil), old...)
		sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
		return dedupeBars(out)
	}
	m := make(map[string]data.KLineBar, len(old)+len(fresh))
	for _, b := range old {
		m[b.Date] = b
	}
	for _, b := range fresh {
		m[b.Date] = b
	}
	out := make([]data.KLineBar, 0, len(m))
	for _, b := range m {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out
}

func dedupeBars(bars []data.KLineBar) []data.KLineBar {
	if len(bars) == 0 {
		return nil
	}
	out := bars[:0]
	prev := ""
	for _, b := range bars {
		if b.Date == prev && len(out) > 0 {
			out[len(out)-1] = b
			continue
		}
		out = append(out, b)
		prev = b.Date
	}
	return out
}

// MergeSeries 将 fresh 与空本地序列合并(不含 IO);Service.Merge 会读盘后再合并。
func MergeSeries(sym data.Symbol, period data.KLinePeriod, fresh data.KLineSeries) data.KLineSeries {
	return mergeSeries(sym, period, data.KLineSeries{Symbol: sym, Period: period}, fresh)
}

func mergeSeries(sym data.Symbol, period data.KLinePeriod, local, fresh data.KLineSeries) data.KLineSeries {
	dec := sym.Kind().Decimals()
	if fresh.Decimals > 0 {
		dec = fresh.Decimals
	}
	if local.Decimals > 0 {
		dec = local.Decimals
	}
	src := fresh.Source
	if src == "" {
		src = local.Source
	}
	adj := fresh.Adjust
	if adj == "" {
		adj = local.Adjust
	}
	bars := MergeBars(local.Bars, fresh.Bars)
	return data.KLineSeries{
		Symbol: sym, Period: period, Bars: bars,
		Source: src, Decimals: dec, Adjust: adj,
	}
}
