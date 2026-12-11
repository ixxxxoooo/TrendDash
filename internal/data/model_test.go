package data

import (
	"math"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

func TestParseSymbol与ResolveCode(t *testing.T) {
	if s, ok := ParseSymbol("sh600519"); !ok || s.Full() != "sh600519" {
		t.Fatal()
	}
	if s, ok := ParseSymbol("fu113.cum"); !ok || s.MarketTag() != "上期所" {
		t.Fatal(s)
	}
	cases := map[string]string{
		"600519": "sh600519", "688981": "sh688981", "000001": "sz000001", "830799": "bj830799",
	}
	for code, want := range cases {
		s, ok := ResolveCode(code)
		if !ok || s.Full() != want {
			t.Fatalf("%s -> %v", code, s)
		}
	}
}

func Test板块识别(t *testing.T) {
	if mustSym(t, "sh688981").Kind() != KindStar {
		t.Fatal()
	}
	if mustSym(t, "sh000001").Kind() != KindIndex {
		t.Fatal()
	}
}

func Test分时序号与轴(t *testing.T) {
	if _, ok := AShareMinuteIndex(9, 29); ok {
		t.Fatal()
	}
	if idx, ok := AShareMinuteIndex(9, 30); !ok || idx != 0 {
		t.Fatal(idx)
	}
	if idx, ok := AShareMinuteIndex(15, 0); !ok || idx != 240 {
		t.Fatal(idx)
	}
	axis := AShareAxis
	if axis.Total() != 240 {
		t.Fatal()
	}
	ticks := axis.TickIndices()
	if len(ticks) != 5 || ticks[2] != 120 {
		t.Fatal(ticks)
	}
	if axis.TickLabel(120) != "11:30/13:00" {
		t.Fatal(axis.TickLabel(120))
	}
}

func TestQuote校验与涨跌(t *testing.T) {
	up := makeTestQuote(t, "sh600519", 10.01, 10.00, ProviderTencent)
	if up.Trend() != TrendUp {
		t.Fatal()
	}
	flat := makeTestQuote(t, "sh600519", 10.00, 10.00, ProviderTencent)
	if flat.Trend() != TrendFlat {
		t.Fatal()
	}
	bad := makeTestQuote(t, "sh600519", 10, 0, ProviderTencent)
	if bad.IsValid() {
		t.Fatal()
	}
}

func Test移动平均(t *testing.T) {
	series := KLineSeries{Bars: []KLineBar{{Close: 1}, {Close: 2}, {Close: 3}}}
	ma := series.MovingAverage(2)
	if !math.IsNaN(ma[0]) || ma[1] != 1.5 || ma[2] != 2.5 {
		t.Fatal(ma)
	}
}

func Test分时完整性(t *testing.T) {
	sym := mustSym(t, "sh600519")
	now := chinatime.Date(2026, 10, 15, 14, 0, 0)
	complete := MinuteSeries{Symbol: sym, Date: "20261015", Bars: []MinuteBar{{Index: 180}}}
	if !complete.IsComplete(now) {
		t.Fatal()
	}
	incomplete := MinuteSeries{Symbol: sym, Date: "20261015", Bars: []MinuteBar{{Index: 120}}}
	if incomplete.IsComplete(now) {
		t.Fatal()
	}
	fut := mustSym(t, "fu113.cum")
	futSeries := MinuteSeries{Symbol: fut, Date: "20261015", Bars: []MinuteBar{{Index: 10}}}
	if !futSeries.IsComplete(now) {
		t.Fatal()
	}
	_ = time.Now()
}
