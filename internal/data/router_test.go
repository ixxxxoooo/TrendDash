package data

import (
	"context"
	"errors"
	"testing"
	"time"
)

func testRouter(providers []Provider, hedge time.Duration) *DefaultRouter {
	cfg := DefaultRouterConfig()
	cfg.HedgeDelay = hedge
	return NewRouter(providers, cfg, time.Now)
}

func Test路由故障转移(t *testing.T) {
	log := &callLog{}
	r := testRouter([]Provider{
		&mockProvider{id: ProviderTencent, log: log, quotes: func() ([]Quote, error) { return nil, errMock }},
		&mockProvider{id: ProviderSina, log: log, quotes: func() ([]Quote, error) {
			return []Quote{makeTestQuote(t, "sh600519", 10, 9.5, ProviderSina)}, nil
		}},
	}, 150*time.Millisecond)
	res, err := r.Quotes(context.Background(), []Symbol{mustSym(t, "sh600519")})
	if err != nil || res.Provider != ProviderSina {
		t.Fatal(err, res.Provider)
	}
	if log.count(ProviderTencent) != 1 || log.count(ProviderSina) != 1 {
		t.Fatal(log.calls)
	}
}

func Test对冲请求(t *testing.T) {
	log := &callLog{}
	r := testRouter([]Provider{
		&mockProvider{id: ProviderTencent, log: log, quotes: func() ([]Quote, error) {
			time.Sleep(5 * time.Second)
			return []Quote{makeTestQuote(t, "sh600519", 10, 9.5, ProviderTencent)}, nil
		}},
		&mockProvider{id: ProviderSina, log: log, quotes: func() ([]Quote, error) {
			return []Quote{makeTestQuote(t, "sh600519", 10, 9.5, ProviderSina)}, nil
		}},
	}, 150*time.Millisecond)
	start := time.Now()
	res, err := r.Quotes(context.Background(), []Symbol{mustSym(t, "sh600519")})
	if err != nil || res.Provider != ProviderSina {
		t.Fatal(err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("对冲过慢")
	}
}

func Test脏数据转移(t *testing.T) {
	log := &callLog{}
	r := testRouter([]Provider{
		&mockProvider{id: ProviderTencent, log: log, quotes: func() ([]Quote, error) {
			return []Quote{makeTestQuote(t, "sh600519", 10, 0, ProviderTencent)}, nil
		}},
		&mockProvider{id: ProviderSina, log: log, quotes: func() ([]Quote, error) {
			return []Quote{makeTestQuote(t, "sh600519", 10, 9.5, ProviderSina)}, nil
		}},
	}, 50*time.Millisecond)
	res, err := r.Quotes(context.Background(), []Symbol{mustSym(t, "sh600519")})
	if err != nil || res.Provider != ProviderSina {
		t.Fatal(err)
	}
}

func Test搜索空结果不转移(t *testing.T) {
	log := &callLog{}
	r := testRouter([]Provider{
		&mockProvider{id: ProviderTencent, log: log, search: func(string) ([]SearchResult, error) { return nil, nil }},
	}, 50*time.Millisecond)
	res, err := r.Search(context.Background(), "zzz")
	if err != nil || len(res.Value) != 0 || log.count(ProviderSina) != 0 {
		t.Fatal(err, res, log.calls)
	}
}

func TestMinuteExcluding(t *testing.T) {
	log := &callLog{}
	sym := mustSym(t, "sh600519")
	r := testRouter([]Provider{
		&mockProvider{id: ProviderTencent, log: log, minute: func(Symbol) (MinuteSeries, error) {
			return MinuteSeries{Symbol: sym, PrevClose: 9, Bars: []MinuteBar{{Index: 3}}}, nil
		}},
		&mockProvider{id: ProviderSina, log: log, minute: func(Symbol) (MinuteSeries, error) {
			return MinuteSeries{Symbol: sym, PrevClose: 9, Bars: []MinuteBar{{Index: 200}}}, nil
		}},
	}, 50*time.Millisecond)
	res, err := r.MinuteExcluding(context.Background(), sym, []ProviderID{ProviderTencent})
	if err != nil || res.Provider != ProviderSina {
		t.Fatal(err, res.Provider)
	}
}

func Test熔断器(t *testing.T) {
	now := time.Unix(0, 0)
	b := NewCircuitBreaker(3, 30*time.Second)
	b.RecordFailure(now)
	b.RecordFailure(now)
	if !b.IsAvailable(now) {
		t.Fatal()
	}
	b.RecordFailure(now)
	if b.IsAvailable(now) {
		t.Fatal()
	}
	later := now.Add(31 * time.Second)
	if !b.IsAvailable(later) {
		t.Fatal()
	}
	b.BeginAttempt(later)
	if b.State() != BreakerHalfOpen || b.IsAvailable(later) {
		t.Fatal(b.State())
	}
}

func Test期货覆盖度与补查(t *testing.T) {
	log := &callLog{}
	em := &futuresMock{id: ProviderEastmoney, serves: map[string]bool{"113.cum": true, "100.N225": true}, log: log}
	sina := &futuresMock{id: ProviderSina, serves: map[string]bool{"113.cum": true}, log: log}
	r := NewRouter([]Provider{sina, em}, DefaultRouterConfig(), time.Now)
	syms := []Symbol{mustSym(t, "fu113.cum"), mustSym(t, "fu100.N225")}
	res, err := r.Quotes(context.Background(), syms)
	if err != nil || res.Provider != ProviderEastmoney || len(res.Value) != 2 {
		t.Fatal(err, res)
	}
	if log.count(ProviderSina) != 0 {
		t.Fatal()
	}
}

type futuresMock struct {
	id     ProviderID
	serves map[string]bool
	log    *callLog
}

func (f *futuresMock) ID() ProviderID { return f.id }
func (f *futuresMock) Capabilities() map[Capability]bool {
	return map[Capability]bool{CapQuotes: true, CapFuturesQuotes: true, CapFuturesMinute: true}
}
func (f *futuresMock) CanServe(c Capability, sym *Symbol) bool {
	if sym == nil {
		return f.Capabilities()[c]
	}
	if !sym.IsFuture() {
		return c == CapQuotes
	}
	return f.serves[sym.Code]
}
func (f *futuresMock) FetchQuotes(_ context.Context, symbols []Symbol) ([]Quote, error) {
	f.log.add(f.id)
	var out []Quote
	for _, s := range symbols {
		if f.serves[s.Code] {
			out = append(out, Quote{Symbol: s, Name: s.Code, Price: 10, PrevClose: 9, Open: 9, High: 10, Low: 9, Volume: 1, Amount: 1, Source: f.id})
		}
	}
	return out, nil
}
func (f *futuresMock) FetchMinute(context.Context, Symbol) (MinuteSeries, error) {
	return MinuteSeries{}, ErrUnsupported
}
func (f *futuresMock) FetchKLine(context.Context, Symbol, KLinePeriod) (KLineSeries, error) {
	return KLineSeries{}, ErrUnsupported
}
func (f *futuresMock) Search(context.Context, string) ([]SearchResult, error) {
	return nil, ErrUnsupported
}
func (f *futuresMock) SearchFutures(context.Context, string) ([]SearchResult, error) {
	return nil, ErrUnsupported
}

func Test全部失败(t *testing.T) {
	r := testRouter([]Provider{
		&mockProvider{id: ProviderTencent, quotes: func() ([]Quote, error) { return nil, errMock }},
		&mockProvider{id: ProviderSina, quotes: func() ([]Quote, error) { return nil, errMock }},
	}, 50*time.Millisecond)
	_, err := r.Quotes(context.Background(), []Symbol{mustSym(t, "sh600519")})
	var fail *AllSourcesFailedError
	if !errors.As(err, &fail) {
		t.Fatal(err)
	}
}
