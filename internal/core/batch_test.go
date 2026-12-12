package core

import (
	"fmt"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestSplitBatch(t *testing.T) {
	got, trunc := SplitBatch("600519, 000858\n贵州茅台、腾讯控股;zgpa\t“300750” (abc123)")
	want := []string{"600519", "000858", "贵州茅台", "腾讯控股", "zgpa", "300750", "abc123"}
	if trunc || fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("拆分结果 %v truncated=%v, 期望 %v", got, trunc, want)
	}
	if toks, _ := SplitBatch("  \n , ; "); len(toks) != 0 {
		t.Fatalf("纯分隔符应得到空: %v", toks)
	}
}

func TestSplitBatchTruncate(t *testing.T) {
	var s string
	for i := 0; i < BatchMax+5; i++ {
		s += fmt.Sprintf("%06d ", i)
	}
	toks, trunc := SplitBatch(s)
	if len(toks) != BatchMax || !trunc {
		t.Fatalf("应截断到 %d 个: %d truncated=%v", BatchMax, len(toks), trunc)
	}
}

func TestClassifyBatch(t *testing.T) {
	a := data.Symbol{Market: data.MarketSH, Code: "600519"}
	b := data.Symbol{Market: data.MarketSZ, Code: "000858"}
	c := data.Symbol{Market: data.MarketSZ, Code: "300750"}
	table := map[string]data.Symbol{"600519": a, "gzmt": a, "000858": b, "300750": c}
	resolve := func(tok string) (data.SearchResult, bool) {
		s, ok := table[tok]
		return data.SearchResult{Symbol: s, Name: tok}, ok
	}
	rows := ClassifyBatch([]string{"600519", "gzmt", "000858", "300750", "xyz"}, resolve,
		func(s data.Symbol) bool { return s == b })
	want := []BatchStatus{BatchOK, BatchRepeat, BatchDup, BatchOK, BatchBad}
	for i, r := range rows {
		if r.Status != want[i] {
			t.Errorf("第 %d 项(%s)状态 %v, 期望 %v", i, r.Token, r.Status, want[i])
		}
	}
	if add := BatchAddable(rows); len(add) != 2 || add[0].Symbol != a || add[1].Symbol != c {
		t.Fatalf("可添加项不对: %v", add)
	}
}
