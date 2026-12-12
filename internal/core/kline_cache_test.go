package core

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// localArchive 模拟「本地已经存过历史」的归档:Local 立即返回,Series 故意很慢(模拟增量请求)。
type localArchive struct {
	bars  []data.KLineBar
	delay time.Duration
}

func (a *localArchive) Series(ctx context.Context, sym data.Symbol, p data.KLinePeriod, adj data.KLineAdjust) (data.KLineSeries, error) {
	select {
	case <-time.After(a.delay):
	case <-ctx.Done():
		return data.KLineSeries{}, ctx.Err()
	}
	return data.KLineSeries{Symbol: sym, Period: p, Bars: a.bars}, nil
}

func (a *localArchive) Merge(_ data.Symbol, _ data.KLinePeriod, _ data.KLineAdjust, fresh data.KLineSeries) (data.KLineSeries, error) {
	return fresh, nil
}

func (a *localArchive) Local(sym data.Symbol, p data.KLinePeriod, _ data.KLineAdjust) (data.KLineSeries, bool) {
	return data.KLineSeries{Symbol: sym, Period: p, Bars: a.bars}, true
}

func testBars(n int) []data.KLineBar {
	out := make([]data.KLineBar, n)
	for i := range out {
		out[i] = data.KLineBar{Date: time.Date(2026, 1, 1+i, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), Open: 10, Close: 11, High: 12, Low: 9}
	}
	return out
}

// 本地已经存过日 K 时,点击(开始 Watch)要立刻拿到数据,而不是等增量网络请求返回。
func TestWatchKLineShowsLocalImmediately(t *testing.T) {
	r := &fakeRouter{klineFn: func(context.Context, data.Symbol, data.KLinePeriod) (data.Routed[data.KLineSeries], error) {
		return data.Routed[data.KLineSeries]{}, context.Canceled
	}}
	store := NewQuoteStore(r, NewTradingClock(), StaticPower{}, nil)
	sym, _ := data.ParseSymbol("sh600519")
	arc := &localArchive{bars: testBars(300), delay: 2 * time.Second}
	store.SetArchive(arc, func(data.Symbol) bool { return true })

	got := make(chan KLineState, 4)
	start := time.Now()
	stop := store.WatchKLine(sym, data.PeriodDay, data.AdjustNone, time.Hour, func(st KLineState) { got <- st })
	defer stop()
	select {
	case st := <-got:
		if st.Series == nil || len(st.Series.Bars) != 300 || st.Loading {
			t.Fatalf("首次回调应直接带本地 300 根历史,实际 %+v", st)
		}
		if d := time.Since(start); d > time.Second {
			t.Fatalf("本地历史应立即显示,却等了 %v", d)
		}
	case <-time.After(time.Second):
		t.Fatal("1 秒内没有拿到本地历史")
	}
}

// 分钟 K 在有效期内的会话缓存不重复请求(收盘后 30 分钟内再点同一周期直接用)。
func TestMinuteKLineSessionNotRefetched(t *testing.T) {
	var calls atomic.Int32
	r := &fakeRouter{klineFn: func(_ context.Context, sym data.Symbol, p data.KLinePeriod) (data.Routed[data.KLineSeries], error) {
		calls.Add(1)
		return data.Routed[data.KLineSeries]{Value: data.KLineSeries{Symbol: sym, Period: p, Bars: testBars(50)}}, nil
	}}
	store := NewQuoteStore(r, NewTradingClock(), StaticPower{}, nil)
	// 固定在周日:不在交易时段,有效期 30 分钟。
	store.now = func() time.Time { return time.Date(2026, 12, 13, 12, 0, 0, 0, time.FixedZone("CST", 8*3600)) }
	sym, _ := data.ParseSymbol("sh600519")

	run := func() {
		done := make(chan struct{}, 4)
		stop := store.WatchKLine(sym, data.PeriodM30, data.AdjustNone, time.Hour, func(st KLineState) {
			if st.Series != nil {
				select {
				case done <- struct{}{}:
				default:
				}
			}
		})
		defer stop()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("没有拿到 K 线")
		}
		time.Sleep(50 * time.Millisecond)
	}
	run()
	run()
	if n := calls.Load(); n != 1 {
		t.Fatalf("第二次点击应直接用会话缓存,路由只应被请求 1 次,实际 %d", n)
	}
}
