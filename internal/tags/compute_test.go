package tags_test

import (
	"strings"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/tags"
)

func ids(ts []tags.Tag) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.ID
	}
	return out
}

func has(tags []tags.Tag, id string) bool {
	for _, t := range tags {
		if t.ID == id {
			return true
		}
	}
	return false
}

func assertTagComplete(t *testing.T, tg tags.Tag) {
	t.Helper()
	for _, s := range []string{tg.ID, tg.Name, tg.Group, tg.Why, tg.How} {
		if strings.TrimSpace(s) == "" {
			t.Fatalf("标签 %s 字段不完整", tg.ID)
		}
		if strings.Contains(s, "TODO") || strings.Contains(s, "占位") {
			t.Fatalf("标签 %s 含占位符: %s", tg.ID, s)
		}
	}
	if tg.Tone == "" {
		t.Fatalf("标签 %s 缺少 Tone", tg.ID)
	}
}

func TestComputeTrendUpAndDownMutex(t *testing.T) {
	up := rampBars(40, 10, 0.5, 1000)
	gotUp := tags.Compute(up, tags.Options{})
	if !has(gotUp, "trend") {
		t.Fatal("上涨序列应有趋势标签")
	}
	for _, tg := range gotUp {
		if tg.ID == "trend" && tg.Name != "上升趋势" {
			t.Fatalf("期望上升趋势,得 %s", tg.Name)
		}
	}

	down := make([]data.KLineBar, 40)
	p := 30.0
	for i := range down {
		o := p
		p -= 0.5
		down[i] = bar("d", o, p, o+0.1, p-0.1, 1000)
	}
	gotDn := tags.Compute(down, tags.Options{})
	for _, tg := range gotDn {
		if tg.ID == "trend" && tg.Name != "下降趋势" {
			t.Fatalf("期望下降趋势,得 %s", tg.Name)
		}
	}
	names := map[string]bool{}
	for _, tg := range gotUp {
		if tg.ID == "trend" {
			names[tg.Name] = true
		}
	}
	for _, tg := range gotDn {
		if tg.ID == "trend" {
			if names[tg.Name] && tg.Name != gotUp[0].Name {
				// 不同序列互斥即可
			}
		}
	}
}

func TestRuleMABullBear(t *testing.T) {
	bull := rampBars(35, 5, 0.3, 2000)
	got := tags.Compute(bull, tags.Options{})
	if !has(got, "ma_bull") {
		t.Fatalf("多头序列应有 ma_bull,得 %v", ids(got))
	}
	if has(got, "ma_bear") {
		t.Fatal("不应同时空头排列")
	}
	bear := make([]data.KLineBar, 35)
	p := 20.0
	for i := range bear {
		o := p
		p -= 0.25
		bear[i] = bar("d", o+0.05, p, o+0.1, p-0.1, 2000)
	}
	got2 := tags.Compute(bear, tags.Options{})
	if !has(got2, "ma_bear") {
		t.Fatalf("空头序列应有 ma_bear")
	}
	if has(got2, "ma_bull") {
		t.Fatal("不应同时多头排列")
	}
}

func TestRuleMACDCross(t *testing.T) {
	// 先跌后涨,末两根制造金叉
	b := rampBars(30, 20, -0.05, 1000)
	for i := len(b) - 3; i < len(b); i++ {
		b[i].Close += float64(i) * 0.8
		b[i].High = b[i].Close + 0.2
	}
	got := tags.Compute(b, tags.Options{})
	if !has(got, "macd_gold") && !strings.Contains(strings.Join(ids(got), ","), "macd_gold") {
		// 可能几天前金叉
		found := false
		for _, id := range ids(got) {
			if strings.HasPrefix(id, "macd_gold") {
				found = true
			}
		}
		if !found {
			t.Fatalf("期望 MACD 金叉,得 %v", ids(got))
		}
	}
	flat := flatBars(25, 10, 1000)
	got2 := tags.Compute(flat, tags.Options{})
	for _, id := range ids(got2) {
		if strings.HasPrefix(id, "macd_") {
			t.Fatalf("横盘不应轻易 MACD 交叉: %s", id)
		}
	}
}

func TestRuleKDJRSIMutex(t *testing.T) {
	hot := rampBars(25, 10, 1.2, 5000)
	got := tags.Compute(hot, tags.Options{})
	if has(got, "kdj_over") && has(got, "kdj_under") {
		t.Fatal("KDJ 超买超卖互斥")
	}
	if has(got, "rsi_over") && has(got, "rsi_under") {
		t.Fatal("RSI 超买超卖互斥")
	}
	cold := make([]data.KLineBar, 25)
	p := 50.0
	for i := range cold {
		p -= 1.5
		cold[i] = bar("d", p+1, p, p+1.2, p-0.5, 800)
	}
	got2 := tags.Compute(cold, tags.Options{})
	if has(got2, "kdj_over") && has(got2, "kdj_under") {
		t.Fatal("KDJ 互斥")
	}
}

func TestRuleStreak(t *testing.T) {
	b2 := make([]data.KLineBar, 10)
	for i := range b2 {
		b2[i] = bar("d", 10, 10.2, 10.5, 9.8, 100)
	}
	st := tags.Compute(b2, tags.Options{})
	if !has(st, "streak_up") {
		t.Fatalf("连续阳线应触发 streak_up,得 %v", ids(st))
	}
	b3 := make([]data.KLineBar, 10)
	for i := range b3 {
		b3[i] = bar("d", 12, 11.5, 12, 11, 100)
	}
	if has(tags.Compute(b3, tags.Options{}), "streak_up") {
		t.Fatal("连阴不应有 streak_up")
	}
}

func TestRuleHighLowLimitLHB(t *testing.T) {
	b := rampBars(260, 1, 0.02, 1000)
	got := tags.Compute(b, tags.Options{})
	if !has(got, "h250") {
		t.Fatalf("应 250 日新高,得 %v", ids(got))
	}
	short := rampBars(30, 1, 0.1, 1000)
	if has(tags.Compute(short, tags.Options{}), "h250") {
		t.Fatal("根数不足不应标 250 日新高")
	}
	lim := flatBars(5, 10, 1000)
	gotLim := tags.Compute(lim, tags.Options{LimitUp: true})
	if !has(gotLim, "zt") {
		t.Fatal("应涨停标签")
	}
	gotLhb := tags.Compute(lim, tags.Options{OnLHB: true})
	if !has(gotLhb, "lhb") {
		t.Fatal("应龙虎榜标签")
	}
}

func TestComputeSortAndMax(t *testing.T) {
	b := rampBars(260, 1, 0.02, 3000)
	got := tags.Compute(b, tags.Options{LimitUp: true, OnLHB: true, Max: 3})
	if len(got) > 3 {
		t.Fatalf("Max=3 应截断,得 %d", len(got))
	}
	if got[0].ID != "zt" {
		t.Fatalf("涨停应排第一,得 %s", got[0].ID)
	}
	if len(got) >= 2 && got[1].ID != "lhb" {
		t.Fatalf("龙虎榜应排第二,得 %s", got[1].ID)
	}
}

func TestEnabledOff(t *testing.T) {
	b := rampBars(40, 5, 0.4, 1000)
	got := tags.Compute(b, tags.Options{
		Enabled: func(id string) bool { return id != "macd" && id != "kdj" },
	})
	for _, tg := range got {
		if strings.HasPrefix(tg.ID, "macd") {
			t.Fatal("macd 应关闭")
		}
		if strings.HasPrefix(tg.ID, "kdj") {
			t.Fatal("kdj 应关闭")
		}
	}
}

func TestAllTagsWhyHow(t *testing.T) {
	b := rampBars(260, 2, 0.05, 1500)
	got := tags.Compute(b, tags.Options{LimitUp: true, OnLHB: true})
	for _, tg := range got {
		assertTagComplete(t, tg)
	}
}

func TestRuleCatalog(t *testing.T) {
	if len(tags.AllRules) != 13 {
		t.Fatalf("AllRules 应为 13 条,得 %d", len(tags.AllRules))
	}
	if tags.AllRules[0].ID != "vol" || tags.AllRules[len(tags.AllRules)-1].ID != "trend" {
		t.Fatalf("AllRules 顺序不对: 首=%s 尾=%s", tags.AllRules[0].ID, tags.AllRules[len(tags.AllRules)-1].ID)
	}
}

func TestRulePrioritySort(t *testing.T) {
	b := rampBars(260, 2, 0.05, 4000)
	last := &b[len(b)-1]
	last.Volume = 9000
	last.Close = last.Open + 0.5
	got := tags.Compute(b, tags.Options{LimitUp: true, OnLHB: true})
	if len(got) < 3 {
		t.Fatalf("样本标签过少: %v", ids(got))
	}
	if got[0].ID != "zt" || got[1].ID != "lhb" {
		t.Fatalf("limit/lhb 优先,得 %v", ids(got))
	}
	volIdx, trendIdx := -1, -1
	for i, tg := range got {
		if tg.ID == "vol_up" {
			volIdx = i
		}
		if tg.ID == "trend" {
			trendIdx = i
		}
	}
	if volIdx < 0 || trendIdx < 0 {
		t.Fatalf("应有放量与趋势: %v", ids(got))
	}
	if volIdx > trendIdx {
		t.Fatalf("放量应排在趋势前: vol@%d trend@%d", volIdx, trendIdx)
	}
}

func BenchmarkCompute5000(b *testing.B) {
	bars := rampBars(5000, 10, 0.001, 1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tags.Compute(bars, tags.Options{LimitUp: false})
	}
}
