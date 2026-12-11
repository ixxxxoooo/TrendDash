package core

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestRankResults(t *testing.T) {
	a, _ := data.ParseSymbol("sz000001")
	b, _ := data.ParseSymbol("sh000001")
	c, _ := data.ParseSymbol("sz000589")
	dsym, _ := data.ParseSymbol("sh600519")
	ranked := RankResults([]data.SearchResult{
		{Symbol: a, Name: "平安银行", Pinyin: "payh"},
		{Symbol: b, Name: "上证指数", Pinyin: "szzs"},
		{Symbol: a, Name: "平安银行", Pinyin: "payh"},
	}, "000001")
	if len(ranked) != 2 {
		t.Fatalf("dedupe len=%d", len(ranked))
	}
	ranked2 := RankResults([]data.SearchResult{
		{Symbol: c, Name: "贵州轮胎", Pinyin: "gzlt"},
		{Symbol: dsym, Name: "贵州茅台", Pinyin: "gzmt"},
	}, "gzmt")
	if ranked2[0].Symbol.Full() != "sh600519" {
		t.Fatal("pinyin prefix rank")
	}
}

func TestSearcher缓存(t *testing.T) {
	var calls int32
	sym, _ := data.ParseSymbol("sh600519")
	r := &fakeRouter{
		searchFn: func(ctx context.Context, kw string) (data.Routed[[]data.SearchResult], error) {
			atomic.AddInt32(&calls, 1)
			return data.Routed[[]data.SearchResult]{
				Value:    []data.SearchResult{{Symbol: sym, Name: "贵州茅台", Pinyin: "gzmt"}},
				Provider: data.ProviderTencent,
			}, nil
		},
		futFn: func(ctx context.Context, kw string) (data.Routed[[]data.SearchResult], error) {
			return data.Routed[[]data.SearchResult]{}, nil
		},
	}
	s := NewSearcher(r)
	ctx := context.Background()
	if _, err := s.Search(ctx, "gzmt"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Search(ctx, "gzmt"); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("calls=%d", calls)
	}
}

func TestSearcher双失败(t *testing.T) {
	r := &fakeRouter{
		searchFn: func(ctx context.Context, kw string) (data.Routed[[]data.SearchResult], error) {
			return data.Routed[[]data.SearchResult]{}, errors.New("fail")
		},
		futFn: func(ctx context.Context, kw string) (data.Routed[[]data.SearchResult], error) {
			return data.Routed[[]data.SearchResult]{}, errors.New("fail")
		},
	}
	s := NewSearcher(r)
	_, err := s.Search(context.Background(), "600519")
	if err == nil {
		t.Fatal("expected error")
	}
}
