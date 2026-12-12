package gui

import (
	"math"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func risingBars(n int) []data.KLineBar {
	bars := make([]data.KLineBar, n)
	for i := range bars {
		p := 100 + float64(i)
		bars[i] = data.KLineBar{Open: p - .5, Close: p, High: p + 1, Low: p - 1, Volume: 100}
	}
	return bars
}

func TestIndicatorsRising(t *testing.T) {
	ix := computeIndicators(risingBars(60))
	last := len(ix.dif) - 1
	if ix.dif[last] <= 0 || ix.dif[last] < ix.dea[last] {
		t.Fatalf("持续上涨 DIF 应为正且在 DEA 之上: dif=%v dea=%v", ix.dif[last], ix.dea[last])
	}
	if ix.rsi[last] < 99 {
		t.Fatalf("单边上涨 RSI 应接近 100: %v", ix.rsi[last])
	}
	if ix.k[last] < 80 || ix.j[last] < ix.k[last] {
		t.Fatalf("单边上涨 KDJ 应超买且 J>K: k=%v j=%v", ix.k[last], ix.j[last])
	}
	if !math.IsNaN(ix.bollM[18]) || math.IsNaN(ix.bollM[19]) {
		t.Fatal("BOLL 前 19 根应为 NaN,第 20 根起有值")
	}
	if !(ix.bollU[30] > ix.bollM[30] && ix.bollM[30] > ix.bollL[30]) {
		t.Fatal("上轨 > 中轨 > 下轨")
	}
	if got := ix.slice(10, 20); len(got.dif) != 10 || len(got.bollU) != 10 {
		t.Fatalf("窗口切片长度不对: %d", len(got.dif))
	}
}

func TestIndicatorsFlatAndEmpty(t *testing.T) {
	if r := computeIndicators(nil); r.dif != nil {
		t.Fatal("空序列应返回空指标")
	}
	flat := make([]data.KLineBar, 30)
	for i := range flat {
		flat[i] = data.KLineBar{Open: 10, Close: 10, High: 10, Low: 10}
	}
	ix := computeIndicators(flat)
	if math.Abs(ix.dif[29]) > 1e-9 || math.Abs(ix.k[29]-50) > 1e-9 {
		t.Fatalf("价格不变时 MACD=0、KDJ=50: dif=%v k=%v", ix.dif[29], ix.k[29])
	}
}
