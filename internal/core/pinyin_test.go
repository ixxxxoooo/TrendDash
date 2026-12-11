package core

import (
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestPinyinInitials(t *testing.T) {
	cases := map[string]string{
		"贵州茅台":     "gzmt",
		"平安银行":     "payh",
		"*ST工智":    "stgz",
		"沪深300ETF": "hs300etf",
	}
	for in, want := range cases {
		if got := PinyinInitials(in); got != want {
			t.Fatalf("%q => %q want %q", in, got, want)
		}
	}
}

func TestMatchItem(t *testing.T) {
	it := WatchItem{Name: "贵州茅台", Pinyin: "gzmt"}
	sym, _ := data.ParseSymbol("sh600519")
	it.Symbol = sym
	if !MatchItem(it, "gzmt") || !MatchItem(it, "茅台") || !MatchItem(it, "6005") {
		t.Fatal("应匹配")
	}
	if MatchItem(it, "xyz") {
		t.Fatal("不应匹配")
	}
	if !MatchItem(it, "") {
		t.Fatal("空关键字应匹配全部")
	}
}
