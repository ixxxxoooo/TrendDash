package gui

import (
	"strings"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/tags"
)

func TestPrimaryListTagLabel(t *testing.T) {
	ts := []tags.Tag{{ID: "trend_up", Name: "上升趋势"}, {ID: "macd_gold", Name: "MACD金叉"}}
	if got := primaryListTagLabel(ts); got != "MACD金叉" {
		t.Fatalf("应跳过趋势类标签,得到 %q", got)
	}
	ts = []tags.Tag{{ID: "lim_up", Name: "涨停(10%)"}}
	if got := primaryListTagLabel(ts); got != "涨停" {
		t.Fatalf("应去掉括号,得到 %q", got)
	}
}

func TestTagFilterHint(t *testing.T) {
	if h := tagFilterHint("茅台"); h != "" {
		t.Fatal("非 # 模式不应提示")
	}
	if h := tagFilterHint("#"); !strings.Contains(h, "标签过滤") {
		t.Fatalf("应有标签提示: %q", h)
	}
}
