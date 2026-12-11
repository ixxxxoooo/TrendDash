package core

import (
	"context"
	"sync"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// fakeRouter 测试用行情路由。
type fakeRouter struct {
	mu sync.Mutex

	quotesFn func(context.Context, []data.Symbol) (data.Routed[[]data.Quote], error)
	minuteFn func(context.Context, data.Symbol) (data.Routed[data.MinuteSeries], error)
	minuteEx func(context.Context, data.Symbol, []data.ProviderID) (data.Routed[data.MinuteSeries], error)
	klineFn  func(context.Context, data.Symbol, data.KLinePeriod) (data.Routed[data.KLineSeries], error)
	searchFn func(context.Context, string) (data.Routed[[]data.SearchResult], error)
	futFn    func(context.Context, string) (data.Routed[[]data.SearchResult], error)
}

func (f *fakeRouter) Quotes(ctx context.Context, symbols []data.Symbol) (data.Routed[[]data.Quote], error) {
	f.mu.Lock()
	fn := f.quotesFn
	f.mu.Unlock()
	return fn(ctx, symbols)
}

func (f *fakeRouter) Minute(ctx context.Context, sym data.Symbol) (data.Routed[data.MinuteSeries], error) {
	f.mu.Lock()
	fn := f.minuteFn
	f.mu.Unlock()
	return fn(ctx, sym)
}

func (f *fakeRouter) MinuteExcluding(ctx context.Context, sym data.Symbol, exclude []data.ProviderID) (data.Routed[data.MinuteSeries], error) {
	f.mu.Lock()
	fn := f.minuteEx
	f.mu.Unlock()
	if fn == nil {
		return f.Minute(ctx, sym)
	}
	return fn(ctx, sym, exclude)
}

func (f *fakeRouter) KLine(ctx context.Context, sym data.Symbol, period data.KLinePeriod) (data.Routed[data.KLineSeries], error) {
	f.mu.Lock()
	fn := f.klineFn
	f.mu.Unlock()
	return fn(ctx, sym, period)
}

func (f *fakeRouter) Search(ctx context.Context, keyword string) (data.Routed[[]data.SearchResult], error) {
	f.mu.Lock()
	fn := f.searchFn
	f.mu.Unlock()
	return fn(ctx, keyword)
}

func (f *fakeRouter) SearchFutures(ctx context.Context, keyword string) (data.Routed[[]data.SearchResult], error) {
	f.mu.Lock()
	fn := f.futFn
	f.mu.Unlock()
	return fn(ctx, keyword)
}

func (f *fakeRouter) Statuses() []data.ProviderStatus { return nil }
