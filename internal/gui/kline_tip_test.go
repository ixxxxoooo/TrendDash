package gui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestKlineTipLines(t *testing.T) {
	sym, _ := data.ParseSymbol("SH600519")
	bars := make([]data.KLineBar, 120)
	for i := range bars {
		bars[i] = data.KLineBar{
			Date: fmt.Sprintf("2026-01-%02d", i%28+1), Open: 100 + float64(i), High: 101 + float64(i),
			Low: 99 + float64(i), Close: 100.5 + float64(i), Volume: 1000, Amount: 1e8,
		}
	}
	se := data.KLineSeries{Symbol: sym, Period: data.PeriodDay, Bars: bars, Decimals: 2}
	view := klineView{Count: 90, Off: 10}
	kc := newKLineChart(se, view, core.KIndVolume, true, false)
	pal := chartPalette{up: redColor(false), down: greenColor(false), text: colT2}
	lines := kc.klineTip(40, pal)
	if len(lines) < 4 {
		t.Fatalf("悬浮窗行数过少: %d", len(lines))
	}
	txt := strings.Join(func() []string {
		out := make([]string, len(lines))
		for i, l := range lines {
			out[i] = l.Text
		}
		return out
	}(), " ")
	for _, want := range []string{"开", "高", "低", "收", "量", "振幅", "当期涨跌", "至今涨跌", "MA5"} {
		if !strings.Contains(txt, want) {
			t.Errorf("悬浮窗应含 %q,全文: %s", want, txt)
		}
	}
}

func TestKlineHoverOverlayGUI(t *testing.T) {
	_, tt := newMainTester(t)
	if err := tt.Click("日K"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	r, ok := tt.Find("回到最新")
	if !ok {
		t.Fatal("找不到图表控件")
	}
	p := ui.Point{X: r.X + 120, Y: r.Y + 180}
	tt.MoveTo(p)
	settle(tt)
	if !tt.HasText("至今涨跌") || !tt.HasText("振幅") {
		t.Errorf("K 线悬浮窗应显示至今涨跌与振幅,实际: %q", tt.Texts())
	}
	saveShot(t, tt, "kline-tip")
}

func TestMinuteAuctionChipGUI(t *testing.T) {
	_, tt := newMainTester(t)
	if err := tt.Click("竞价"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	saveShot(t, tt, "minute-auction")
}
