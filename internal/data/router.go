package data

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

// RouterConfig 路由配置。
type RouterConfig struct {
	HedgeDelay       time.Duration
	FailureThreshold int
	OpenDuration     time.Duration
	LatencyPrior     map[ProviderID]time.Duration
}

// DefaultRouterConfig 默认路由配置。
func DefaultRouterConfig() RouterConfig {
	return RouterConfig{
		HedgeDelay:       1200 * time.Millisecond,
		FailureThreshold: 3,
		OpenDuration:     30 * time.Second,
		LatencyPrior: map[ProviderID]time.Duration{
			ProviderTencent:     300 * time.Millisecond,
			ProviderSina:        400 * time.Millisecond,
			ProviderYahoo:       900 * time.Millisecond,
			ProviderTradingView: 1200 * time.Millisecond,
		},
	}
}

// Coverage 数据源对一组标的的覆盖程度。
type Coverage int

const (
	CoverageNone Coverage = iota
	CoveragePartial
	CoverageFull
)

// DefaultRouter 多源高可用路由实现。
type DefaultRouter struct {
	mu        sync.Mutex
	providers map[ProviderID]Provider
	order     []ProviderID
	config    RouterConfig
	clock     func() time.Time
	stats     map[ProviderID]*routerStats
}

type routerStats struct {
	ewmaLatency time.Duration
	successRate float64
	breaker     *CircuitBreaker
	lastError   string
	lastSuccess time.Time
	total       int
}

// NewRouter 构造路由器。
func NewRouter(providers []Provider, cfg RouterConfig, clock func() time.Time) *DefaultRouter {
	if clock == nil {
		clock = time.Now
	}
	if cfg.HedgeDelay <= 0 {
		cfg.HedgeDelay = DefaultRouterConfig().HedgeDelay
	}
	r := &DefaultRouter{
		providers: make(map[ProviderID]Provider, len(providers)),
		order:     make([]ProviderID, 0, len(providers)),
		config:    cfg,
		clock:     clock,
		stats:     make(map[ProviderID]*routerStats),
	}
	for _, p := range providers {
		id := p.ID()
		r.providers[id] = p
		r.order = append(r.order, id)
		prior := cfg.LatencyPrior[id]
		if prior <= 0 {
			prior = 500 * time.Millisecond
		}
		r.stats[id] = &routerStats{
			ewmaLatency: prior,
			successRate: 1,
			breaker:     NewCircuitBreaker(cfg.FailureThreshold, cfg.OpenDuration),
		}
	}
	return r
}

// NewDefaultRouter 装配默认路由器:数据源来自注册表(registry.go),
// 统一走带重试的 HTTP 客户端(网络抖动 / 5xx / 空响应自动重试一次)。
func NewDefaultRouter() *DefaultRouter {
	http := NewRetryHTTPClient(NewNetHTTPClient(3 * time.Second))
	providers := applyFaultInjection(BuildProviders(http))
	return NewRouter(providers, DefaultRouterConfig(), time.Now)
}

func (r *DefaultRouter) Quotes(ctx context.Context, symbols []Symbol) (Routed[[]Quote], error) {
	var stocks, futures []Symbol
	for _, s := range symbols {
		if s.IsFuture() {
			futures = append(futures, s)
		} else {
			stocks = append(stocks, s)
		}
	}
	if len(futures) == 0 {
		return r.routeQuotes(ctx, stocks, false, nil)
	}
	if len(stocks) == 0 {
		return r.routeQuotes(ctx, futures, true, nil)
	}
	stockR, stockErr := r.routeQuotes(ctx, stocks, false, nil)
	futR, futErr := r.routeQuotes(ctx, futures, true, nil)
	switch {
	case stockErr == nil && futErr == nil:
		return Routed[[]Quote]{
			Value: append(stockR.Value, futR.Value...), Provider: stockR.Provider,
			Latency: maxDuration(stockR.Latency, futR.Latency),
		}, nil
	case stockErr == nil:
		return stockR, nil
	case futErr == nil:
		return futR, nil
	default:
		return Routed[[]Quote]{}, stockErr
	}
}

func (r *DefaultRouter) routeQuotes(ctx context.Context, symbols []Symbol, futures bool, excluding map[ProviderID]bool) (Routed[[]Quote], error) {
	result, err := r.routeQuoteBatch(ctx, symbols, futures, excluding)
	if err != nil {
		return result, err
	}
	// 第一个数据源只返回了一部分标的(缺的可能是它不覆盖、停牌或解析失败),
	// 缺的那些换其它数据源补齐;期货 / 全球指数最多补 3 轮,A 股补 2 轮。
	tried := map[ProviderID]bool{result.Provider: true}
	rounds := 2
	if futures {
		rounds = 3
	}
	for round := 0; round < rounds; round++ {
		got := map[Symbol]bool{}
		for _, q := range result.Value {
			got[q.Symbol] = true
		}
		var missing []Symbol
		for _, s := range symbols {
			if !got[s] {
				missing = append(missing, s)
			}
		}
		if len(missing) == 0 {
			break
		}
		extra, err := r.routeQuoteBatch(ctx, missing, futures, tried)
		if err != nil {
			break
		}
		tried[extra.Provider] = true
		result.Value = append(result.Value, extra.Value...)
	}
	return result, nil
}

func (r *DefaultRouter) routeQuoteBatch(ctx context.Context, symbols []Symbol, futures bool, excluding map[ProviderID]bool) (Routed[[]Quote], error) {
	capability := CapQuotes
	if futures {
		capability = CapFuturesQuotes
	}
	n := len(symbols)
	return routerExecute(r, ctx, capability, excluding, nil, func(p Provider) Coverage {
		return ProviderCoverage(p, capability, symbols)
	}, func(quotes []Quote) bool {
		if n == 0 {
			return true
		}
		for _, q := range quotes {
			if q.IsValid() {
				return true
			}
		}
		return false
	}, func(p Provider) ([]Quote, error) {
		raw, err := p.FetchQuotes(ctx, symbols)
		if err != nil {
			return nil, err
		}
		var valid []Quote
		for _, q := range raw {
			if q.IsValid() {
				valid = append(valid, q)
			}
		}
		return valid, nil
	})
}

func (r *DefaultRouter) Minute(ctx context.Context, sym Symbol) (Routed[MinuteSeries], error) {
	return r.MinuteExcluding(ctx, sym, nil)
}

// MinuteExcluding 获取分时并排除指定数据源。
func (r *DefaultRouter) MinuteExcluding(ctx context.Context, sym Symbol, excluding []ProviderID) (Routed[MinuteSeries], error) {
	cap := CapMinute
	if sym.IsFuture() {
		cap = CapFuturesMinute
	}
	return routerExecute(r, ctx, cap, excludingSet(excluding), nil, func(p Provider) Coverage {
		return ProviderCoverage(p, cap, []Symbol{sym})
	}, func(s MinuteSeries) bool {
		return len(s.Bars) > 0 && s.PrevClose > 0
	}, func(p Provider) (MinuteSeries, error) {
		return p.FetchMinute(ctx, sym)
	})
}

func (r *DefaultRouter) KLine(ctx context.Context, sym Symbol, period KLinePeriod) (Routed[KLineSeries], error) {
	return r.KLineExcluding(ctx, sym, period, nil)
}

// KLineExcluding 获取 K 线并排除指定数据源。
func (r *DefaultRouter) KLineExcluding(ctx context.Context, sym Symbol, period KLinePeriod, excluding []ProviderID) (Routed[KLineSeries], error) {
	priority := []ProviderID{ProviderTencent, ProviderSina, ProviderYahoo, ProviderTradingView}
	return routerExecute(r, ctx, CapKLine, excludingSet(excluding), priority, func(p Provider) Coverage {
		return ProviderCoverage(p, CapKLine, []Symbol{sym})
	}, func(s KLineSeries) bool { return len(s.Bars) > 0 }, func(p Provider) (KLineSeries, error) {
		return p.FetchKLine(ctx, sym, period)
	})
}

func (r *DefaultRouter) Search(ctx context.Context, keyword string) (Routed[[]SearchResult], error) {
	return r.SearchExcluding(ctx, keyword, nil)
}

// SearchExcluding 搜索 A 股并排除指定数据源。
func (r *DefaultRouter) SearchExcluding(ctx context.Context, keyword string, excluding []ProviderID) (Routed[[]SearchResult], error) {
	return routerExecute(r, ctx, CapSearch, excludingSet(excluding), nil, func(p Provider) Coverage {
		return ProviderCoverage(p, CapSearch, nil)
	}, func([]SearchResult) bool { return true }, func(p Provider) ([]SearchResult, error) {
		return p.Search(ctx, keyword)
	})
}

func (r *DefaultRouter) SearchFutures(ctx context.Context, keyword string) (Routed[[]SearchResult], error) {
	return r.SearchFuturesExcluding(ctx, keyword, nil)
}

// SearchFuturesExcluding 搜索期货/全球指数并排除指定数据源。
func (r *DefaultRouter) SearchFuturesExcluding(ctx context.Context, keyword string, excluding []ProviderID) (Routed[[]SearchResult], error) {
	return routerExecute(r, ctx, CapFuturesSearch, excludingSet(excluding), nil, func(p Provider) Coverage {
		return ProviderCoverage(p, CapFuturesSearch, nil)
	}, func([]SearchResult) bool { return true }, func(p Provider) ([]SearchResult, error) {
		return p.SearchFutures(ctx, keyword)
	})
}

func (r *DefaultRouter) Statuses() []ProviderStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]ProviderStatus, 0, len(r.order))
	for _, id := range r.order {
		st := r.stats[id]
		if st == nil {
			continue
		}
		out = append(out, ProviderStatus{
			ID: id, EWMALatency: st.ewmaLatency, SuccessRate: st.successRate, Breaker: st.breaker.State(),
			LastError: st.lastError, LastSuccess: st.lastSuccess, TotalRequest: st.total,
		})
	}
	return out
}

// ProviderCoverage 计算数据源覆盖度。
func ProviderCoverage(p Provider, capability Capability, symbols []Symbol) Coverage {
	if !p.Capabilities()[capability] {
		return CoverageNone
	}
	if len(symbols) == 0 {
		return CoverageFull
	}
	served := 0
	for _, s := range symbols {
		sym := s
		if p.CanServe(capability, &sym) {
			served++
		}
	}
	switch {
	case served == len(symbols):
		return CoverageFull
	case served == 0:
		return CoverageNone
	default:
		return CoveragePartial
	}
}

func excludingSet(ids []ProviderID) map[ProviderID]bool {
	if len(ids) == 0 {
		return nil
	}
	m := make(map[ProviderID]bool, len(ids))
	for _, id := range ids {
		m[id] = true
	}
	return m
}

type execResult[T any] struct {
	id      ProviderID
	value   T
	err     error
	latency time.Duration
}

func routerExecute[T any](
	r *DefaultRouter,
	ctx context.Context,
	_ Capability,
	excluding map[ProviderID]bool,
	priority []ProviderID,
	coverage func(Provider) Coverage,
	validate func(T) bool,
	operation func(Provider) (T, error),
) (Routed[T], error) {
	candidates := r.rankedCandidates(excluding, priority, coverage)
	if len(candidates) == 0 {
		return Routed[T]{}, ErrUnsupported
	}
	hedge := r.config.HedgeDelay
	var lastErr error
	for i := 0; i < len(candidates); i++ {
		id := candidates[i]
		p := r.providers[id]
		r.mu.Lock()
		r.stats[id].breaker.BeginAttempt(r.clock())
		r.mu.Unlock()
		ch := make(chan execResult[T], 1)
		go timedExec(p, validate, operation, ch)

		var fin execResult[T]
		skippedHedge := false
		if i+1 < len(candidates) {
			timer := time.NewTimer(hedge)
			select {
			case <-ctx.Done():
				timer.Stop()
				return Routed[T]{}, ctx.Err()
			case fin = <-ch:
				timer.Stop()
			case <-timer.C:
				nextID := candidates[i+1]
				nextP := r.providers[nextID]
				r.mu.Lock()
				r.stats[nextID].breaker.BeginAttempt(r.clock())
				r.mu.Unlock()
				ch2 := make(chan execResult[T], 1)
				go timedExec(nextP, validate, operation, ch2)
				select {
				case fin = <-ch:
				case fin = <-ch2:
					id = nextID
					skippedHedge = true
				case <-ctx.Done():
					return Routed[T]{}, ctx.Err()
				}
			}
		} else {
			select {
			case fin = <-ch:
			case <-ctx.Done():
				return Routed[T]{}, ctx.Err()
			}
		}
		fin.id = id
		if fin.err == nil {
			r.recordSuccess(fin.id, fin.latency)
			return Routed[T]{Value: fin.value, Provider: fin.id, Latency: fin.latency}, nil
		}
		if errors.Is(fin.err, context.Canceled) {
			return Routed[T]{}, fin.err
		}
		r.recordFailure(fin.id, fin.err)
		lastErr = fin.err
		if skippedHedge {
			i++
		}
	}
	if lastErr == nil {
		lastErr = &AllSourcesFailedError{Reason: "无可用数据源"}
	}
	return Routed[T]{}, &AllSourcesFailedError{Reason: lastErr.Error()}
}

func timedExec[T any](p Provider, validate func(T) bool, operation func(Provider) (T, error), ch chan<- execResult[T]) {
	start := time.Now()
	val, err := operation(p)
	lat := time.Since(start)
	if err == nil && !validate(val) {
		err = &InvalidDataError{Reason: "校验未通过"}
	}
	ch <- execResult[T]{id: p.ID(), value: val, err: err, latency: lat}
}

func (r *DefaultRouter) rankedCandidates(excluding map[ProviderID]bool, priority []ProviderID, coverage func(Provider) Coverage) []ProviderID {
	r.mu.Lock()
	now := r.clock()
	level := make(map[ProviderID]Coverage)
	for _, id := range r.order {
		if excluding != nil && excluding[id] {
			continue
		}
		if p := r.providers[id]; p != nil {
			level[id] = coverage(p)
		}
	}
	var capable []ProviderID
	for _, id := range r.order {
		if level[id] != CoverageNone {
			capable = append(capable, id)
		}
	}
	pool := capable
	var available []ProviderID
	for _, id := range capable {
		if r.stats[id].breaker.IsAvailable(now) {
			available = append(available, id)
		}
	}
	if len(available) > 0 {
		pool = available
	}
	pri := func(id ProviderID) int {
		for i, p := range priority {
			if p == id {
				return i
			}
		}
		return 1 << 20
	}
	score := func(id ProviderID) float64 {
		st := r.stats[id]
		return float64(st.ewmaLatency) * (1 + 5*(1-st.successRate))
	}
	r.mu.Unlock()
	sort.Slice(pool, func(i, j int) bool {
		a, b := pool[i], pool[j]
		la, lb := int(level[a]), int(level[b])
		if la != lb {
			return la > lb
		}
		pa, pb := pri(a), pri(b)
		if pa != pb {
			return pa < pb
		}
		return score(a) < score(b)
	})
	return pool
}

func (r *DefaultRouter) recordSuccess(id ProviderID, latency time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	st := r.stats[id]
	st.ewmaLatency = time.Duration(float64(st.ewmaLatency)*0.7 + float64(latency)*0.3)
	st.successRate = st.successRate*0.9 + 0.1
	st.breaker.RecordSuccess()
	st.lastSuccess = r.clock()
	st.total++
}

func (r *DefaultRouter) recordFailure(id ProviderID, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	st := r.stats[id]
	st.successRate *= 0.9
	st.breaker.RecordFailure(r.clock())
	st.lastError = err.Error()
	st.total++
}

func maxDuration(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}
