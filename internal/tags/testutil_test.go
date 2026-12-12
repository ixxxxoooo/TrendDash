package tags_test

import (
	"math"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func bar(date string, o, c, h, l, v float64) data.KLineBar {
	return data.KLineBar{Date: date, Open: o, Close: c, High: h, Low: l, Volume: v}
}

// flatBars 生成 n 根横盘 K 线,便于在此基础上改最后一根做判定。
func flatBars(n int, price, vol float64) []data.KLineBar {
	out := make([]data.KLineBar, n)
	for i := range out {
		d := "2024-01-02"
		if i > 0 {
			d = "2024-01-03"
		}
		out[i] = bar(d, price, price, price+0.5, price-0.5, vol)
	}
	return out
}

// ramp 单调上涨收盘序列。
func rampBars(n int, start, step float64, vol float64) []data.KLineBar {
	out := make([]data.KLineBar, n)
	p := start
	for i := range out {
		o := p
		p += step
		c := p
		out[i] = bar("d", o, c, math.Max(o, c)+0.1, math.Min(o, c)-0.1, vol)
	}
	return out
}

func containsID(ids []string, want string) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}
