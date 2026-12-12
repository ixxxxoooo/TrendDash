package tags

import (
	"math"
	"strconv"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// Closes 提取收盘价序列。
func Closes(bars []data.KLineBar) []float64 {
	out := make([]float64, len(bars))
	for i, b := range bars {
		out[i] = b.Close
	}
	return out
}

// EMA 指数移动平均,首根取源值。
func EMA(src []float64, n int) []float64 {
	out := make([]float64, len(src))
	if len(src) == 0 || n <= 0 {
		return out
	}
	f := 2 / float64(n+1)
	for i, v := range src {
		if i == 0 {
			out[i] = v
			continue
		}
		out[i] = v*f + out[i-1]*(1-f)
	}
	return out
}

// SMA 简单移动平均;不足 period 根为 NaN。
func SMA(src []float64, period int) []float64 {
	out := make([]float64, len(src))
	for i := range out {
		out[i] = math.NaN()
	}
	if period <= 0 {
		return out
	}
	var sum float64
	for i, v := range src {
		sum += v
		if i >= period {
			sum -= src[i-period]
		}
		if i >= period-1 {
			out[i] = sum / float64(period)
		}
	}
	return out
}

// MACD(12,26,9) 返回 DIF、DEA、柱状图(2×(DIF−DEA))。
func MACD(closes []float64) (dif, dea, hist []float64) {
	n := len(closes)
	dif = make([]float64, n)
	dea = make([]float64, n)
	hist = make([]float64, n)
	if n == 0 {
		return dif, dea, hist
	}
	e12, e26 := EMA(closes, 12), EMA(closes, 26)
	for i := range closes {
		dif[i] = e12[i] - e26[i]
	}
	dea = EMA(dif, 9)
	for i := range closes {
		hist[i] = (dif[i] - dea[i]) * 2
	}
	return dif, dea, hist
}

// KDJ(9,3,3) 返回 K、D、J;K/D 初值 50。
func KDJ(bars []data.KLineBar) (k, d, j []float64) {
	n := len(bars)
	k, d, j = make([]float64, n), make([]float64, n), make([]float64, n)
	kv, dv := 50.0, 50.0
	for i := range bars {
		from := max(0, i-8)
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, b := range bars[from : i+1] {
			lo = math.Min(lo, b.Low)
			hi = math.Max(hi, b.High)
		}
		rsv := 50.0
		if hi > lo {
			rsv = (bars[i].Close - lo) / (hi - lo) * 100
		}
		kv = (2*kv + rsv) / 3
		dv = (2*dv + kv) / 3
		k[i], d[i], j[i] = kv, dv, 3*kv-2*dv
	}
	return k, d, j
}

// RSI(14) Wilder 平滑。
func RSI(closes []float64, period int) []float64 {
	if period <= 0 {
		period = 14
	}
	n := len(closes)
	out := make([]float64, n)
	var ag, al float64
	for i := range closes {
		if i == 0 {
			out[i] = 50
			continue
		}
		diff := closes[i] - closes[i-1]
		g, l := math.Max(diff, 0), math.Max(-diff, 0)
		if i <= period {
			ag += g / float64(period)
			al += l / float64(period)
		} else {
			ag = (ag*float64(period-1) + g) / float64(period)
			al = (al*float64(period-1) + l) / float64(period)
		}
		if al == 0 {
			out[i] = 100
		} else {
			out[i] = 100 - 100/(1+ag/al)
		}
	}
	return out
}

// BOLL(20,2) 返回上轨、中轨、下轨;前 19 根为 NaN。
func BOLL(closes []float64, period int, mul float64) (upper, mid, lower []float64) {
	if period <= 0 {
		period = 20
	}
	if mul <= 0 {
		mul = 2
	}
	n := len(closes)
	upper, mid, lower = nanSlice(n), nanSlice(n), nanSlice(n)
	for i := period - 1; i < n; i++ {
		var sum float64
		for _, c := range closes[i-period+1 : i+1] {
			sum += c
		}
		mean := sum / float64(period)
		var vr float64
		for _, c := range closes[i-period+1 : i+1] {
			vr += (c - mean) * (c - mean)
		}
		sd := math.Sqrt(vr / float64(period))
		upper[i], mid[i], lower[i] = mean+mul*sd, mean, mean-mul*sd
	}
	return upper, mid, lower
}

// VolSMA 成交量简单均量。
func VolSMA(bars []data.KLineBar, period int) []float64 {
	vols := make([]float64, len(bars))
	for i, b := range bars {
		vols[i] = b.Volume
	}
	return SMA(vols, period)
}

func nanSlice(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	return out
}

func fmt2(v float64) string {
	return formatFloat(v, 2)
}

func fmt1(v float64) string {
	return formatFloat(v, 1)
}

func formatFloat(v float64, prec int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	return strconv.FormatFloat(v, 'f', prec, 64)
}
