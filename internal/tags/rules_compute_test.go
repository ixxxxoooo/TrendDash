package tags_test

import (
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/tags"
)

func TestRuleBOLLUpDown(t *testing.T) {
	b := rampBars(22, 10, 0.2, 1000)
	last := &b[len(b)-1]
	last.Close = last.Close * 1.25
	last.High = last.Close + 0.5
	got := tags.Compute(b, tags.Options{})
	if !has(got, "boll_up") {
		t.Fatalf("应破上轨,得 %v", ids(got))
	}
	b2 := rampBars(22, 20, -0.3, 1000)
	last2 := &b2[len(b2)-1]
	last2.Close = last2.Close * 0.75
	last2.Low = last2.Close - 0.5
	got2 := tags.Compute(b2, tags.Options{})
	if !has(got2, "boll_dn") {
		t.Fatalf("应破下轨,得 %v", ids(got2))
	}
	if has(got2, "boll_up") {
		t.Fatal("下破时不应同时上轨")
	}
}

func TestRuleMA20Cross(t *testing.T) {
	b := make([]data.KLineBar, 25)
	for i := range b {
		p := 8.0
		if i >= 20 {
			p = 12.0
		}
		b[i] = bar("d", p-0.1, p, p+0.2, p-0.2, 1000)
	}
	b[len(b)-2].Close = 7.5
	b[len(b)-1].Close = 12.5
	b[len(b)-1].High = 13
	got := tags.Compute(b, tags.Options{})
	found := false
	for _, id := range ids(got) {
		if id == "ma20_up" || id == "ma20_up_1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("应站上 MA20,得 %v", ids(got))
	}
}

func TestRuleVolUpDown(t *testing.T) {
	b := flatBars(8, 10, 1000)
	b[len(b)-1].Volume = 50
	if !has(tags.Compute(b, tags.Options{}), "vol_dn") {
		t.Fatal("末根缩量应触发 vol_dn")
	}
	b2 := flatBars(8, 10, 100)
	b2[len(b2)-1].Volume = 500
	if !has(tags.Compute(b2, tags.Options{}), "vol_up") {
		t.Fatal("末根放量应触发 vol_up")
	}
}

func TestRuleKDJOverOversold(t *testing.T) {
	hot := rampBars(15, 5, 0.2, 2000)
	for i := len(hot) - 9; i < len(hot); i++ {
		hot[i].Close += float64(i) * 3
		hot[i].High = hot[i].Close + 0.1
		hot[i].Low = hot[i].Close - 5
	}
	if !has(tags.Compute(hot, tags.Options{}), "kdj_over") {
		t.Fatal("急涨应 KDJ 超买")
	}
	flat := flatBars(30, 10, 1000)
	for _, tg := range tags.Compute(flat, tags.Options{}) {
		if tg.ID == "kdj_over" || tg.ID == "kdj_under" {
			t.Fatalf("横盘不应 KDJ 极端: %s", tg.ID)
		}
	}
}

func TestRuleRSIOverOversold(t *testing.T) {
	hot := rampBars(20, 5, 2.0, 2000)
	if !has(tags.Compute(hot, tags.Options{}), "rsi_over") {
		t.Fatal("急涨应 RSI 超买")
	}
	cold := make([]data.KLineBar, 20)
	p := 40.0
	for i := range cold {
		p -= 2
		cold[i] = bar("d", p+1, p, p+0.5, p-1, 1000)
	}
	if !has(tags.Compute(cold, tags.Options{}), "rsi_under") {
		t.Fatal("急跌应 RSI 超卖")
	}
}
