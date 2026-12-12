package gui

import (
	"context"
	"sync"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// indexDailyReader 两市成交「放量 / 缩量」要用沪、深、北三个指数的日 K。
// 指数不在本地历史库里,所以看板刷新时自己拉一次(走行情路由,有缓存),
// 拉不到再退回本地历史库(用户在详情里看过指数日 K 时会有)。
type indexDailyReader struct {
	m    *Model
	mu   sync.Mutex
	bars map[data.Symbol][]data.KLineBar
	at   map[data.Symbol]time.Time
}

func newIndexDailyReader(m *Model) *indexDailyReader {
	return &indexDailyReader{m: m, bars: map[data.Symbol][]data.KLineBar{}, at: map[data.Symbol]time.Time{}}
}

// prefetch 并发刷新指数日 K;同一指数 10 分钟内不重复请求。
func (r *indexDailyReader) prefetch(ctx context.Context, ids []string) {
	if r.m.Store == nil {
		return
	}
	var wg sync.WaitGroup
	for _, id := range ids {
		sym, ok := data.ParseSymbol(id)
		if !ok {
			continue
		}
		r.mu.Lock()
		fresh := time.Since(r.at[sym]) < 10*time.Minute && len(r.bars[sym]) > 0
		r.mu.Unlock()
		if fresh {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			ser, err := r.m.Store.KLine(ctx, sym, data.PeriodDay)
			if err != nil || len(ser.Bars) == 0 {
				return
			}
			r.mu.Lock()
			r.bars[sym] = ser.Bars
			r.at[sym] = time.Now()
			r.mu.Unlock()
		}()
	}
	wg.Wait()
}

// DailyBars 实现 market.DailyBarsReader。
func (r *indexDailyReader) DailyBars(sym data.Symbol) ([]data.KLineBar, bool) {
	r.mu.Lock()
	bars := r.bars[sym]
	r.mu.Unlock()
	if len(bars) > 0 {
		return bars, true
	}
	if r.m.svc != nil && r.m.svc.History != nil {
		return historyDaily{r.m.svc.History}.DailyBars(sym)
	}
	return nil, false
}
