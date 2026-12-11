package core

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func testSymbol(code string) data.Symbol {
	s, _ := data.ParseSymbol(code)
	return s
}

func TestQuoteStoreRefresh复用与节流(t *testing.T) {
	var inflight int32
	var calls int32
	now := time.Date(2026, 10, 16, 10, 0, 0, 0, time.UTC)
	r := &fakeRouter{
		quotesFn: func(ctx context.Context, syms []data.Symbol) (data.Routed[[]data.Quote], error) {
			atomic.AddInt32(&inflight, 1)
			defer atomic.AddInt32(&inflight, -1)
			atomic.AddInt32(&calls, 1)
			time.Sleep(50 * time.Millisecond)
			return data.Routed[[]data.Quote]{Value: []data.Quote{{
				Symbol: testSymbol("sh600519"), Price: 100, PrevClose: 90,
			}}, Provider: data.ProviderTencent}, nil
		},
		minuteFn: func(ctx context.Context, sym data.Symbol) (data.Routed[data.MinuteSeries], error) {
			return data.Routed[data.MinuteSeries]{}, errors.New("skip")
		},
	}
	store := NewQuoteStore(r, NewTradingClock(), StaticPower{}, func() []data.Symbol {
		return []data.Symbol{testSymbol("sh600519")}
	})
	store.now = func() time.Time { return now }
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); store.Refresh(context.Background(), ReasonManual) }()
	go func() { defer wg.Done(); store.Refresh(context.Background(), ReasonManual) }()
	wg.Wait()
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("calls=%d want 1", calls)
	}
	now = now.Add(2 * time.Second)
	store.Refresh(context.Background(), ReasonManual)
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("after throttle calls=%d", calls)
	}
}

func TestWatchMinuteStop无泄漏(t *testing.T) {
	r := &fakeRouter{
		quotesFn: func(ctx context.Context, syms []data.Symbol) (data.Routed[[]data.Quote], error) {
			return data.Routed[[]data.Quote]{}, nil
		},
		minuteFn: func(ctx context.Context, sym data.Symbol) (data.Routed[data.MinuteSeries], error) {
			return data.Routed[data.MinuteSeries]{
				Value:    data.MinuteSeries{Symbol: sym, PrevClose: 1, Bars: []data.MinuteBar{{Index: 0, Price: 1}}},
				Provider: data.ProviderTencent,
			}, nil
		},
	}
	store := NewQuoteStore(r, NewTradingClock(), StaticPower{}, nil)
	store.now = time.Now
	store.sleepCtx = func(ctx context.Context, d time.Duration) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Millisecond):
			return nil
		}
	}
	before := runtime.NumGoroutine()
	var n atomic.Int32
	stop := store.WatchMinute(testSymbol("sh600519"), time.Second, func(s MinuteState) {
		n.Add(1)
	})
	time.Sleep(30 * time.Millisecond)
	stop()
	time.Sleep(30 * time.Millisecond)
	after := runtime.NumGoroutine()
	if after > before+2 {
		t.Fatalf("goroutine leak before=%d after=%d", before, after)
	}
}

func TestMinute换源择优(t *testing.T) {
	calls := 0
	r := &fakeRouter{}
	r.minuteFn = func(ctx context.Context, sym data.Symbol) (data.Routed[data.MinuteSeries], error) {
		calls++
		if calls == 1 {
			return data.Routed[data.MinuteSeries]{
				Value: data.MinuteSeries{
					Symbol: sym, PrevClose: 10, Date: "20261016",
					Bars: []data.MinuteBar{{Index: 0, Price: 1}},
				},
				Provider: data.ProviderTencent,
			}, nil
		}
		return data.Routed[data.MinuteSeries]{
			Value: data.MinuteSeries{
				Symbol: sym, PrevClose: 10, Date: "20261016",
				Bars: []data.MinuteBar{{Index: 0, Price: 1}, {Index: 50, Price: 2}},
			},
			Provider: data.ProviderSina,
		}, nil
	}
	r.minuteEx = func(ctx context.Context, sym data.Symbol, ex []data.ProviderID) (data.Routed[data.MinuteSeries], error) {
		return r.minuteFn(ctx, sym)
	}
	store := NewQuoteStore(r, NewTradingClock(), StaticPower{}, nil)
	store.now = func() time.Time { return time.Date(2026, 10, 16, 10, 30, 0, 0, time.UTC) }
	series, ok := store.Minute(context.Background(), testSymbol("sh600519"), 0)
	if !ok || series.LastIndex() < 50 {
		t.Fatalf("best minute index=%d calls=%d", series.LastIndex(), calls)
	}
}
