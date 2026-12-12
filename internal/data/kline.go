package data

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"
)

type sinaKLineLayout int

const (
	sinaLayoutAShare sinaKLineLayout = iota
	sinaLayoutDomesticFutures
	sinaLayoutGlobalFutures
	sinaLayoutUSIndex
)

// aggregateKLine 将升序日线聚合为周/月线。
func aggregateKLine(bars []KLineBar, period KLinePeriod) []KLineBar {
	if period == PeriodDay {
		return bars
	}
	var result []KLineBar
	lastKey := ""
	for _, bar := range bars {
		k := klinePeriodKey(bar.Date, period)
		if k == lastKey && len(result) > 0 {
			last := result[len(result)-1]
			result[len(result)-1] = KLineBar{
				Date: bar.Date, Open: last.Open, Close: bar.Close,
				High: math.Max(last.High, bar.High), Low: math.Min(last.Low, bar.Low),
				Volume: last.Volume + bar.Volume, Amount: last.Amount + bar.Amount,
			}
		} else {
			result = append(result, bar)
		}
		lastKey = k
	}
	return result
}

func klinePeriodKey(date string, period KLinePeriod) string {
	switch period {
	case PeriodDay:
		return date
	case PeriodMonth:
		if len(date) >= 7 {
			return date[:7]
		}
		return date
	case PeriodWeek:
		t, err := time.Parse("2006-01-02", date)
		if err != nil {
			return date
		}
		y, w := t.ISOWeek()
		return strconv.Itoa(y) + "-W" + strconv.Itoa(w)
	}
	return date
}

func parseSinaKLine(data []byte, sym Symbol, period KLinePeriod, layout sinaKLineLayout, scale float64) (KLineSeries, error) {
	text := string(data)
	l := strings.IndexByte(text, '[')
	r := strings.LastIndexByte(text, ']')
	if l < 0 || r <= l {
		return KLineSeries{}, &InvalidDataError{Reason: "新浪K线结构"}
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(text[l:r+1]), &rows); err != nil {
		return KLineSeries{}, &InvalidDataError{Reason: "新浪K线结构"}
	}
	isIndex := sym.Kind() == KindIndex
	num := func(row map[string]any, keys ...string) float64 {
		for _, k := range keys {
			if v, ok := parseDouble(row[k]); ok {
				return v
			}
		}
		return 0
	}
	var daily []KLineBar
	for _, row := range rows {
		date, _ := row["day"].(string)
		if date == "" {
			date, _ = row["d"].(string)
		}
		if date == "" {
			date, _ = row["date"].(string)
		}
		o := num(row, "open", "o")
		h := num(row, "high", "h")
		l := num(row, "low", "l")
		c := num(row, "close", "c")
		if c <= 0 || h < l {
			continue
		}
		if period.IsMinute() {
			if len(date) > 16 { // yyyy-MM-dd HH:mm:ss → yyyy-MM-dd HH:mm
				date = date[:16]
			}
		} else if len(date) > 10 {
			date = date[:10]
		}
		vol := num(row, "volume", "v")
		if layout == sinaLayoutAShare {
			if isIndex {
				vol = 0
			} else {
				vol /= 100
			}
		}
		if layout == sinaLayoutUSIndex {
			vol = 0
		}
		daily = append(daily, KLineBar{
			Date: date, Open: o * scale, Close: c * scale, High: h * scale, Low: l * scale, Volume: vol,
		})
	}
	if len(daily) == 0 {
		return KLineSeries{}, &InvalidDataError{Reason: "新浪K线为空"}
	}
	if layout != sinaLayoutAShare && !period.IsMinute() {
		daily = aggregateKLine(daily, period)
	}
	if len(daily) > KLineFetchCount {
		daily = daily[len(daily)-KLineFetchCount:]
	}
	decimals := sym.Kind().Decimals()
	if layout != sinaLayoutAShare {
		if layout == sinaLayoutUSIndex {
			decimals = 2
		} else {
			decimals = inferSinaDecimals(daily[len(daily)-1].Close)
		}
	}
	return KLineSeries{Symbol: sym, Period: period, Bars: daily, Source: ProviderSina, Decimals: decimals, Adjust: AdjustNone}, nil
}

func parseYahooKLine(data []byte, sym Symbol, period KLinePeriod) (KLineSeries, error) {
	chart, err := parseYahooChart(data)
	if err != nil {
		return KLineSeries{}, err
	}
	var bars []KLineBar
	for i, stamp := range chart.timestamps {
		if i >= len(chart.closes) || i >= len(chart.opens) || i >= len(chart.highs) || i >= len(chart.lows) {
			break
		}
		c := chart.closes[i]
		o := chart.opens[i]
		h := chart.highs[i]
		l := chart.lows[i]
		if c == nil || o == nil || h == nil || l == nil || *c <= 0 {
			continue
		}
		t := time.Unix(int64(stamp+chart.gmtOffset), 0).UTC()
		date := t.Format("2006-01-02")
		vol := 0.0
		if i < len(chart.volumes) && chart.volumes[i] != nil {
			vol = *chart.volumes[i]
		}
		bars = append(bars, KLineBar{Date: date, Open: *o, Close: *c, High: *h, Low: *l, Volume: vol})
	}
	if len(bars) == 0 {
		return KLineSeries{}, &InvalidDataError{Reason: "雅虎K线为空"}
	}
	if len(bars) > KLineFetchCount {
		bars = bars[len(bars)-KLineFetchCount:]
	}
	isIndex := strings.HasPrefix(sym.Code, "100.")
	decimals := inferSinaDecimals(bars[len(bars)-1].Close)
	if isIndex {
		decimals = 2
	}
	return KLineSeries{Symbol: sym, Period: period, Bars: bars, Source: ProviderYahoo, Decimals: decimals}, nil
}
