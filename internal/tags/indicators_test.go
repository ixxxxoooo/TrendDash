package tags_test

import (
	"math"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/tags"
)

// guiRefIndicators 逐字复刻 internal/gui/indicator.go 的 computeIndicators 逻辑。
func guiRefIndicators(bars []data.KLineBar) (dif, dea, hist, k, d, j, rsi, bu, bm, bl []float64) {
	n := len(bars)
	if n == 0 {
		return
	}
	closes := make([]float64, n)
	for i, b := range bars {
		closes[i] = b.Close
	}
	ema := func(src []float64, period int) []float64 {
		out := make([]float64, len(src))
		f := 2 / float64(period+1)
		for i, v := range src {
			if i == 0 {
				out[i] = v
				continue
			}
			out[i] = v*f + out[i-1]*(1-f)
		}
		return out
	}
	e12, e26 := ema(closes, 12), ema(closes, 26)
	dif = make([]float64, n)
	for i := range closes {
		dif[i] = e12[i] - e26[i]
	}
	dea = ema(dif, 9)
	hist = make([]float64, n)
	for i := range closes {
		hist[i] = (dif[i] - dea[i]) * 2
	}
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
	rsi = make([]float64, n)
	var ag, al float64
	for i := range closes {
		if i == 0 {
			rsi[i] = 50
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
			rsi[i] = 100
		} else {
			rsi[i] = 100 - 100/(1+ag/al)
		}
	}
	bu, bm, bl = make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range bu {
		bu[i], bm[i], bl[i] = math.NaN(), math.NaN(), math.NaN()
	}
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
		bu[i], bm[i], bl[i] = mean+2*sd, mean, mean-2*sd
	}
	return
}

func TestMACDKDJRSIBOLLMatchGUI(t *testing.T) {
	closes := []float64{10, 10.5, 10.2, 11, 11.3, 10.8, 11.5, 12, 11.7, 12.2, 12.5, 12.1, 12.8, 13, 12.6, 13.2, 13.5, 13.1, 13.8, 14, 13.6, 14.2, 14.5, 14.1, 14.8, 15}
	bars := make([]data.KLineBar, len(closes))
	for i, c := range closes {
		bars[i] = bar("d", c-0.1, c, c+0.2, c-0.2, 1000+float64(i)*10)
	}
	dif, dea, hist := tags.MACD(closes)
	k, d, j := tags.KDJ(bars)
	rsi := tags.RSI(closes, 14)
	u, m, l := tags.BOLL(closes, 20, 2)

	// 末根核对值(与 gui/JS TD.indicators 同口径写死)
	last := len(closes) - 1
	const wantDIF, wantDEA, wantHIST = 0.9931, 0.8869, 0.2122
	const wantK, wantD, wantJ = 85.8345, 83.6442, 90.2150
	const wantRSI = 72.8356
	const wantU, wantM, wantL = 15.2298, 13.2100, 11.1902
	eq := func(a, b float64) bool { return math.Abs(a-b) < 1e-4 }
	if !eq(dif[last], wantDIF) || !eq(dea[last], wantDEA) || !eq(hist[last], wantHIST) {
		t.Fatalf("MACD 末根 得 DIF=%.4f DEA=%.4f HIST=%.4f", dif[last], dea[last], hist[last])
	}
	if !eq(k[last], wantK) || !eq(d[last], wantD) || !eq(j[last], wantJ) {
		t.Fatalf("KDJ 末根 得 K=%.4f D=%.4f J=%.4f", k[last], d[last], j[last])
	}
	if !eq(rsi[last], wantRSI) {
		t.Fatalf("RSI 末根 得 %.4f", rsi[last])
	}
	if !eq(u[last], wantU) || !eq(m[last], wantM) || !eq(l[last], wantL) {
		t.Fatalf("BOLL 末根 得 U=%.4f M=%.4f L=%.4f", u[last], m[last], l[last])
	}
	if math.IsNaN(hist[last]) {
		t.Fatal("MACD hist 不应为 NaN")
	}
	rd, rdea, rhist, rk, rdd, rj, rrsi, ru, rm, rl := guiRefIndicators(bars)
	for i := range closes {
		if dif[i] != rd[i] || dea[i] != rdea[i] || hist[i] != rhist[i] {
			t.Fatalf("MACD 与 gui 参考在 i=%d 不一致", i)
		}
		if k[i] != rk[i] || d[i] != rdd[i] || j[i] != rj[i] {
			t.Fatalf("KDJ 与 gui 参考在 i=%d 不一致", i)
		}
		if rsi[i] != rrsi[i] {
			t.Fatalf("RSI 与 gui 参考在 i=%d 不一致", i)
		}
		if !sameF(u[i], ru[i]) || !sameF(m[i], rm[i]) || !sameF(l[i], rl[i]) {
			t.Fatalf("BOLL 与 gui 参考在 i=%d 不一致", i)
		}
	}
}

func sameF(a, b float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return a == b
}

func TestSMAMACDKnownValues(t *testing.T) {
	// 短序列 MACD 首根 DIF=0
	c := []float64{100, 100}
	dif, dea, _ := tags.MACD(c)
	if dif[0] != 0 || dea[0] != 0 {
		t.Fatalf("两根同价 DIF[0]=%v DEA[0]=%v", dif[0], dea[0])
	}
	ma := tags.SMA(c, 5)
	if !math.IsNaN(ma[0]) {
		t.Fatal("MA5 不足 5 根应为 NaN")
	}
}
