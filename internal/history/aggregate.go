package history

import (
	"math"
	"strconv"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// aggregateKLine 将升序日线聚合为周/月线(与 internal/data/kline.go 一致)。
func aggregateKLine(bars []data.KLineBar, period data.KLinePeriod) []data.KLineBar {
	if period == data.PeriodDay {
		return bars
	}
	var result []data.KLineBar
	lastKey := ""
	for _, bar := range bars {
		k := klinePeriodKey(bar.Date, period)
		if k == lastKey && len(result) > 0 {
			last := result[len(result)-1]
			result[len(result)-1] = data.KLineBar{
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

func klinePeriodKey(date string, period data.KLinePeriod) string {
	switch period {
	case data.PeriodDay:
		return date
	case data.PeriodMonth:
		if len(date) >= 7 {
			return date[:7]
		}
		return date
	case data.PeriodWeek:
		t, err := time.Parse("2006-01-02", date)
		if err != nil {
			return date
		}
		y, w := t.ISOWeek()
		return strconv.Itoa(y) + "-W" + strconv.Itoa(w)
	}
	return date
}

func barsWithAdjust(daily *dayStore, adj data.KLineAdjust) []data.KLineBar {
	n := len(daily.Dates)
	out := make([]data.KLineBar, n)
	for i := 0; i < n; i++ {
		f := daily.Factor[i]
		if adj == data.AdjustNone {
			f = 1
		}
		out[i] = data.KLineBar{
			Date:   daily.Dates[i],
			Open:   daily.Open[i] * f,
			High:   daily.High[i] * f,
			Low:    daily.Low[i] * f,
			Close:  daily.Close[i] * f,
			Volume: daily.Volume[i],
			Amount: 0,
		}
	}
	return out
}
