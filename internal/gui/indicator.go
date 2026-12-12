package gui

import (
	"math"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 技术指标:MACD(12,26,9) · KDJ(9,3,3) · RSI(14) · BOLL(20,2)。
// 全部从完整 K 线序列计算后再按可见窗口切片,翻到哪里指标都连续;与 prototype 的 TD.indicators 同一算法。

// indicatorSet 全序列的指标值(与 bars 等长;BOLL 前 19 根为 NaN)。
type indicatorSet struct {
	dif, dea, hist []float64
	k, d, j        []float64
	rsi            []float64
	bollU, bollM   []float64
	bollL          []float64
}

func ema(src []float64, n int) []float64 {
	out := make([]float64, len(src))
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

// computeIndicators 计算全部指标。
func computeIndicators(bars []data.KLineBar) indicatorSet {
	n := len(bars)
	var r indicatorSet
	if n == 0 {
		return r
	}
	closes := make([]float64, n)
	for i, b := range bars {
		closes[i] = b.Close
	}
	// MACD
	e12, e26 := ema(closes, 12), ema(closes, 26)
	r.dif = make([]float64, n)
	for i := range closes {
		r.dif[i] = e12[i] - e26[i]
	}
	r.dea = ema(r.dif, 9)
	r.hist = make([]float64, n)
	for i := range closes {
		r.hist[i] = (r.dif[i] - r.dea[i]) * 2
	}
	// KDJ:K、D 初值 50,平滑系数 1/3。
	r.k, r.d, r.j = make([]float64, n), make([]float64, n), make([]float64, n)
	k, d := 50.0, 50.0
	for i := range bars {
		from := max(0, i-8)
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, b := range bars[from : i+1] {
			lo, hi = math.Min(lo, b.Low), math.Max(hi, b.High)
		}
		rsv := 50.0
		if hi > lo {
			rsv = (bars[i].Close - lo) / (hi - lo) * 100
		}
		k = (2*k + rsv) / 3
		d = (2*d + k) / 3
		r.k[i], r.d[i], r.j[i] = k, d, 3*k-2*d
	}
	// RSI(14,Wilder 平滑)
	r.rsi = make([]float64, n)
	var ag, al float64
	for i := range closes {
		if i == 0 {
			r.rsi[i] = 50
			continue
		}
		diff := closes[i] - closes[i-1]
		g, l := math.Max(diff, 0), math.Max(-diff, 0)
		if i <= 14 {
			ag += g / 14
			al += l / 14
		} else {
			ag = (ag*13 + g) / 14
			al = (al*13 + l) / 14
		}
		if al == 0 {
			r.rsi[i] = 100
		} else {
			r.rsi[i] = 100 - 100/(1+ag/al)
		}
	}
	// BOLL(20,2)
	r.bollU, r.bollM, r.bollL = nanSlice(n), nanSlice(n), nanSlice(n)
	for i := 19; i < n; i++ {
		var sum float64
		for _, c := range closes[i-19 : i+1] {
			sum += c
		}
		mean := sum / 20
		var vr float64
		for _, c := range closes[i-19 : i+1] {
			vr += (c - mean) * (c - mean)
		}
		sd := math.Sqrt(vr / 20)
		r.bollU[i], r.bollM[i], r.bollL[i] = mean+2*sd, mean, mean-2*sd
	}
	return r
}

func nanSlice(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	return out
}

// slice 取 [from,to) 窗口。
func (s indicatorSet) slice(from, to int) indicatorSet {
	cut := func(a []float64) []float64 {
		if len(a) < to {
			return nil
		}
		return a[from:to]
	}
	return indicatorSet{
		dif: cut(s.dif), dea: cut(s.dea), hist: cut(s.hist), k: cut(s.k), d: cut(s.d), j: cut(s.j),
		rsi: cut(s.rsi), bollU: cut(s.bollU), bollM: cut(s.bollM), bollL: cut(s.bollL),
	}
}
