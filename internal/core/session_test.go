package core

import (
	"strings"
	"testing"
	"time"
)

func TestSessionAt(t *testing.T) {
	c := NewTradingClock()
	cases := []struct {
		name           string
		kind           SessionKind
		y, m, d, h, mi int
	}{
		{"盘前未到竞价", SessionClosed, 2026, 12, 11, 9, 0},
		{"集合竞价", SessionPre, 2026, 12, 11, 9, 20},
		{"上午连续竞价", SessionTrading, 2026, 12, 11, 10, 0},
		{"午休", SessionLunch, 2026, 12, 11, 12, 0},
		{"下午连续竞价", SessionTrading, 2026, 12, 11, 14, 59},
		{"盘后", SessionPost, 2026, 12, 11, 15, 10},
		{"盘后结束", SessionClosed, 2026, 12, 11, 16, 0},
		{"周六", SessionWeekend, 2026, 12, 12, 10, 0},
		{"国庆", SessionHoliday, 2026, 10, 1, 10, 0},
		{"春节", SessionHoliday, 2026, 2, 18, 10, 0},
	}
	for _, tc := range cases {
		got := c.SessionAt(cn(tc.y, time.Month(tc.m), tc.d, tc.h, tc.mi, 0))
		if got.Kind != tc.kind {
			t.Errorf("%s: kind=%v want %v", tc.name, got.Kind, tc.kind)
		}
	}
}

func TestSessionLabel(t *testing.T) {
	c := NewTradingClock()
	hol := c.SessionAt(cn(2026, 10, 1, 10, 0, 0))
	if !strings.Contains(hol.Label(), "国庆节") || !strings.Contains(hol.Label(), "周四 09:15") {
		t.Fatalf("节假日标签: %q", hol.Label())
	}
	wk := c.SessionAt(cn(2026, 12, 12, 10, 0, 0))
	if !strings.Contains(wk.Label(), "周一 09:15") {
		t.Fatalf("周末标签应给出下周一开盘: %q", wk.Label())
	}
	if !c.SessionAt(cn(2026, 12, 11, 10, 0, 0)).Live() || !c.SessionAt(cn(2026, 12, 11, 9, 20, 0)).Warn() {
		t.Fatal("交易中应为 Live,集合竞价应为 Warn")
	}
	if c.SessionAt(cn(2026, 12, 11, 9, 20, 0)).IsOpenForAlerts() {
		t.Fatal("集合竞价不判断提醒")
	}
}
