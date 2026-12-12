package core

import (
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

func cn(y int, mo time.Month, d, h, mi, s int) time.Time {
	return chinatime.Date(y, mo, d, h, mi, s)
}

func TestTradingClock交易日各时段(t *testing.T) {
	c := NewTradingClock()
	tests := []struct {
		t time.Time
		p MarketPhase
	}{
		{cn(2026, 10, 16, 9, 14, 59), PhaseClosed},
		{cn(2026, 10, 16, 9, 15, 0), PhaseTrading},
		{cn(2026, 10, 16, 11, 29, 59), PhaseTrading},
		{cn(2026, 10, 16, 11, 30, 0), PhaseLunch},
		{cn(2026, 10, 16, 12, 59, 59), PhaseLunch},
		{cn(2026, 10, 16, 13, 0, 0), PhaseTrading},
		{cn(2026, 10, 16, 15, 4, 59), PhaseTrading},
		{cn(2026, 10, 16, 15, 5, 0), PhaseClosed},
		{cn(2026, 10, 16, 23, 59, 0), PhaseClosed},
	}
	for _, tc := range tests {
		if got := c.Phase(tc.t); got != tc.p {
			t.Fatalf("%v phase=%v want %v", tc.t, got, tc.p)
		}
	}
}

func TestTradingClock周末与休市日(t *testing.T) {
	c := NewTradingClock()
	if c.Phase(cn(2026, 10, 17, 10, 0, 0)) != PhaseClosed {
		t.Fatal("周六应休市")
	}
	if c.Phase(cn(2026, 10, 18, 10, 0, 0)) != PhaseClosed {
		t.Fatal("周日应休市")
	}
	if c.Phase(cn(2026, 10, 1, 10, 0, 0)) != PhaseClosed {
		t.Fatal("国庆应休市")
	}
}

func TestTradingClock下次开盘(t *testing.T) {
	c := NewTradingClock()
	wantMon := cn(2026, 10, 19, 9, 15, 0)
	if got := c.NextOpen(cn(2026, 10, 16, 16, 0, 0)); !got.Equal(wantMon) {
		t.Fatalf("周五盘后 next=%v want %v", got, wantMon)
	}
	wantSame := cn(2026, 10, 16, 9, 15, 0)
	if got := c.NextOpen(cn(2026, 10, 16, 0, 44, 0)); !got.Equal(wantSame) {
		t.Fatalf("周五盘前 next=%v want %v", got, wantSame)
	}
	wantAfterHoliday := cn(2026, 10, 8, 9, 15, 0) // 国庆 10-01~10-07 全部休市
	if got := c.NextOpen(cn(2026, 9, 30, 16, 0, 0)); !got.Equal(wantAfterHoliday) {
		t.Fatalf("节后 next=%v want %v", got, wantAfterHoliday)
	}
}

func TestTradingClock下一边界秒数(t *testing.T) {
	c := NewTradingClock()
	if d := c.SecondsToNextBoundary(cn(2026, 10, 16, 9, 0, 0)); d != 15*time.Minute {
		t.Fatalf("9:00 边界=%v", d)
	}
	if d := c.SecondsToNextBoundary(cn(2026, 10, 16, 10, 0, 0)); d != 90*time.Minute {
		t.Fatalf("10:00 边界=%v", d)
	}
	if d := c.SecondsToNextBoundary(cn(2026, 10, 16, 12, 0, 0)); d != 60*time.Minute {
		t.Fatalf("12:00 边界=%v", d)
	}
}

func TestFutures开市窗口(t *testing.T) {
	c := NewTradingClock()
	date := func(day, h, mi int) time.Time { return cn(2026, 10, day, h, mi, 0) }
	cases := []struct {
		t    time.Time
		want bool
	}{
		{date(12, 5, 0), false},
		{date(12, 6, 30), true},
		{date(14, 22, 0), true},
		{date(17, 3, 0), true},
		{date(17, 6, 0), false},
		{date(18, 12, 0), false},
	}
	for _, tc := range cases {
		if got := c.FuturesMayBeOpen(tc.t); got != tc.want {
			t.Fatalf("%v futuresMayBeOpen=%v want %v", tc.t, got, tc.want)
		}
	}
}
