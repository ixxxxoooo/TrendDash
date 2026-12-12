package core

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// Flash 价格闪色标记。
type Flash struct {
	Token int
	Trend data.Trend
}

// StoreStatus 行情仓库运行状态。
type StoreStatus struct {
	LastUpdate        time.Time
	Health            Health
	ActiveSource      data.ProviderID
	Refreshing        bool
	LastError         string
	IntervalLabel     string
	MarketClosedToday bool
}

type quoteEntry struct {
	quote      data.Quote
	hasQuote   bool
	flashToken int
	flashTrend data.Trend
}

type minuteCacheEntry struct {
	series    data.MinuteSeries
	fetchedAt time.Time
}

// minuteRouter 支持换源择优的可选接口。
type minuteRouter interface {
	MinuteExcluding(ctx context.Context, sym data.Symbol, exclude []data.ProviderID) (data.Routed[data.MinuteSeries], error)
}

// QuoteStore 行情单一数据源。
type QuoteStore struct {
	Hub
	mu sync.RWMutex

	router   data.Router
	clock    TradingClock
	power    PowerState
	symbols  func() []data.Symbol
	now      func() time.Time
	sleepCtx func(context.Context, time.Duration) error

	quotes          map[data.Symbol]*quoteEntry
	lastUpdate      time.Time
	health          Health
	activeSource    data.ProviderID
	refreshing      bool
	lastError       string
	intervalLabel   string
	marketClosedDay string

	lastAttempt time.Time
	refreshMu   sync.Mutex
	// inflight 非 nil 表示有一次刷新在途;完成时关闭。后来者等它结束后直接返回(在途复用)。
	inflight chan struct{}

	minuteCache    map[data.Symbol]minuteCacheEntry
	minuteInflight map[data.Symbol]*minuteFlight

	minuteWatches map[data.Symbol]*minuteWatch
	klineWatches  map[string]*klineWatch
	klineSession  map[string]data.KLineSeries
	klineSessAt   map[string]time.Time // 会话缓存的写入时间(分钟 K 在有效期内直接复用,不重复请求)
	archive       KLineArchive
	archiveOK     func(data.Symbol) bool
}

type minuteFlight struct {
	wg     sync.WaitGroup
	series *data.MinuteSeries
}

// NewQuoteStore 创建行情仓库。
// symbols 返回需要刷新的全部标的(自选 + 固定 + 悬浮)。
func NewQuoteStore(router data.Router, clock TradingClock, power PowerState, symbols func() []data.Symbol) *QuoteStore {
	if power == nil {
		power = StaticPower{}
	}
	return &QuoteStore{
		router:         router,
		clock:          clock,
		power:          power,
		symbols:        symbols,
		now:            time.Now,
		sleepCtx:       sleep,
		quotes:         make(map[data.Symbol]*quoteEntry),
		minuteCache:    make(map[data.Symbol]minuteCacheEntry),
		minuteInflight: make(map[data.Symbol]*minuteFlight),
		minuteWatches:  make(map[data.Symbol]*minuteWatch),
		klineWatches:   make(map[string]*klineWatch),
		klineSession:   make(map[string]data.KLineSeries),
		klineSessAt:    make(map[string]time.Time),
		health:         HealthOffline,
		intervalLabel:  "—",
	}
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Quote 读取最新行情。
func (s *QuoteStore) Quote(sym data.Symbol) (data.Quote, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.quotes[sym]
	if !ok || !e.hasQuote {
		return data.Quote{}, false
	}
	return e.quote, true
}

// Flash 返回闪色状态。
func (s *QuoteStore) Flash(sym data.Symbol) Flash {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.quotes[sym]
	if !ok {
		return Flash{}
	}
	return Flash{Token: e.flashToken, Trend: e.flashTrend}
}

// Status 返回仓库状态快照。
func (s *QuoteStore) Status() StoreStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	today := chinatime.DayString(s.now())
	return StoreStatus{
		LastUpdate:        s.lastUpdate,
		Health:            s.health,
		ActiveSource:      s.activeSource,
		Refreshing:        s.refreshing,
		LastError:         s.lastError,
		IntervalLabel:     s.intervalLabel,
		MarketClosedToday: s.marketClosedDay == today,
	}
}

// Router 返回数据源路由。
func (s *QuoteStore) Router() data.Router { return s.router }

// Clock 返回交易时钟。
func (s *QuoteStore) Clock() TradingClock { return s.clock }

// Phase 当前市场阶段。
func (s *QuoteStore) Phase() MarketPhase { return s.clock.Phase(s.now()) }

// IsActivelyTrading 标的当前是否可能成交。
func (s *QuoteStore) IsActivelyTrading(sym data.Symbol) bool {
	now := s.now()
	if sym.IsFuture() {
		return s.clock.FuturesMayBeOpen(now)
	}
	return s.clock.Phase(now) != PhaseClosed
}

// SetIntervalLabel 更新刷新间隔文案。
func (s *QuoteStore) SetIntervalLabel(label string) {
	s.mu.Lock()
	s.intervalLabel = label
	s.mu.Unlock()
}

// Refresh 刷新行情;在途复用、手动 1.5s 节流、timer 只刷新开市标的。
func (s *QuoteStore) Refresh(ctx context.Context, reason RefreshReason) {
	if s.power.Suspended() {
		return
	}
	s.refreshMu.Lock()
	if ch := s.inflight; ch != nil {
		s.refreshMu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return
		}
		if reason == ReasonForce { // 用户主动刷新:等在途那次结束后,再取一次最新的
			s.Refresh(ctx, reason)
		}
		return
	}
	now := s.now()
	s.mu.Lock()
	throttled := reason == ReasonManual && now.Sub(s.lastAttempt) < 1500*time.Millisecond
	if !throttled {
		s.lastAttempt = now
	}
	s.mu.Unlock()
	if throttled {
		s.refreshMu.Unlock()
		return
	}
	syms := s.symbolsList(reason)
	if len(syms) == 0 {
		s.refreshMu.Unlock()
		return
	}
	done := make(chan struct{})
	s.inflight = done
	s.mu.Lock()
	s.refreshing = true
	s.mu.Unlock()
	s.refreshMu.Unlock()

	s.performRefresh(ctx, syms)

	s.mu.Lock()
	s.refreshing = false
	s.mu.Unlock()
	s.refreshMu.Lock()
	s.inflight = nil
	close(done)
	s.refreshMu.Unlock()
	s.Notify()
}

func (s *QuoteStore) symbolsList(reason RefreshReason) []data.Symbol {
	var syms []data.Symbol
	if s.symbols != nil {
		syms = append(syms, s.symbols()...)
	}
	if reason != ReasonTimer {
		return syms
	}
	var out []data.Symbol
	for _, sym := range syms {
		if s.IsActivelyTrading(sym) {
			out = append(out, sym)
		}
	}
	return out
}

func (s *QuoteStore) performRefresh(ctx context.Context, syms []data.Symbol) {
	r, err := s.router.Quotes(ctx, syms)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		s.mu.Lock()
		s.lastError = err.Error()
		if s.lastUpdate.IsZero() {
			s.health = HealthOffline
		} else {
			s.health = HealthStale
		}
		s.mu.Unlock()
		return
	}
	s.applyQuotes(r.Value, r.Provider)
}

func (s *QuoteStore) applyQuotes(quotes []data.Quote, src data.ProviderID) {
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, q := range quotes {
		e := s.quotes[q.Symbol]
		if e == nil {
			e = &quoteEntry{}
			s.quotes[q.Symbol] = e
		}
		if e.hasQuote && e.quote.Price != q.Price {
			if q.Price > e.quote.Price {
				e.flashTrend = data.TrendUp
			} else {
				e.flashTrend = data.TrendDown
			}
			e.flashToken++
		}
		e.quote = q
		e.hasQuote = true
	}
	s.lastUpdate = now
	s.activeSource = src
	s.health = HealthOK
	s.lastError = ""
	s.detectClosedDay(quotes, now)
}

func (s *QuoteStore) detectClosedDay(quotes []data.Quote, now time.Time) {
	if s.clock.Phase(now) == PhaseClosed || chinatime.MinuteOfDay(now) < 9*60+35 {
		return
	}
	var times []time.Time
	for _, q := range quotes {
		if !q.Time.IsZero() {
			times = append(times, q.Time)
		}
	}
	if len(times) == 0 {
		return
	}
	today := chinatime.DayString(now)
	allOld := true
	for _, t := range times {
		if chinatime.IsSameDay(t, now) {
			allOld = false
			break
		}
	}
	if allOld {
		s.marketClosedDay = today
	} else if s.marketClosedDay == today {
		s.marketClosedDay = ""
	}
}

// Minute 获取分时(缓存、去重、换源择优)。
func (s *QuoteStore) Minute(ctx context.Context, sym data.Symbol, maxAge time.Duration) (data.MinuteSeries, bool) {
	ttl := maxAge
	if ttl <= 0 {
		if s.IsActivelyTrading(sym) {
			ttl = 8 * time.Second
		} else {
			ttl = 10 * time.Minute
		}
	}
	s.mu.Lock()
	if c, ok := s.minuteCache[sym]; ok && s.now().Sub(c.fetchedAt) < ttl {
		series := c.series
		s.mu.Unlock()
		return series, true
	}
	if s.power.Suspended() {
		if c, ok := s.minuteCache[sym]; ok {
			s.mu.Unlock()
			return c.series, true
		}
		s.mu.Unlock()
		return data.MinuteSeries{}, false
	}
	if fl, ok := s.minuteInflight[sym]; ok {
		s.mu.Unlock()
		wait := make(chan struct{})
		go func() {
			fl.wg.Wait()
			close(wait)
		}()
		select {
		case <-wait:
			if fl.series != nil {
				return *fl.series, true
			}
			return data.MinuteSeries{}, false
		case <-ctx.Done():
			return data.MinuteSeries{}, false
		}
	}
	fl := &minuteFlight{}
	fl.wg.Add(1)
	s.minuteInflight[sym] = fl
	s.mu.Unlock()

	series := s.fetchBestMinute(ctx, sym)
	if series != nil {
		if q, ok := s.Quote(sym); ok && q.PrevClose > 0 && series.PrevClose != q.PrevClose {
			series.PrevClose = q.PrevClose
		}
		s.mu.Lock()
		s.minuteCache[sym] = minuteCacheEntry{series: *series, fetchedAt: s.now()}
		s.mu.Unlock()
	}
	fl.series = series
	fl.wg.Done()
	s.mu.Lock()
	delete(s.minuteInflight, sym)
	s.mu.Unlock()
	if series != nil {
		return *series, true
	}
	s.mu.RLock()
	c, ok := s.minuteCache[sym]
	s.mu.RUnlock()
	if ok {
		return c.series, true
	}
	return data.MinuteSeries{}, false
}

func (s *QuoteStore) fetchBestMinute(ctx context.Context, sym data.Symbol) *data.MinuteSeries {
	first, err := s.router.Minute(ctx, sym)
	if err != nil {
		return nil
	}
	now := s.now()
	if first.Value.IsComplete(now) {
		v := first.Value
		return &v
	}
	if mr, ok := s.router.(minuteRouter); ok {
		second, err := mr.MinuteExcluding(ctx, sym, []data.ProviderID{first.Provider})
		if err == nil {
			if second.Value.IsComplete(now) || second.Value.LastIndex() > first.Value.LastIndex() {
				v := second.Value
				return &v
			}
		}
	} else {
		second, err := s.router.Minute(ctx, sym)
		if err == nil {
			if second.Value.IsComplete(now) || second.Value.LastIndex() > first.Value.LastIndex() {
				v := second.Value
				return &v
			}
		}
	}
	v := first.Value
	return &v
}

// KLineArchive 全历史 K 线的本地归档(由 history.Service 实现)。
//
// 日 / 周 / 月 K 优先从归档读取(归档会在后台一次性补全全部历史并做增量合并);
// 归档不覆盖的标的(期货、全球指数)则把数据源返回的片段合并进归档,越用越长。
type KLineArchive interface {
	Series(ctx context.Context, sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust) (data.KLineSeries, error)
	Merge(sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust, fresh data.KLineSeries) (data.KLineSeries, error)
}

// Invalidate 丢弃某个标的的 K 线会话缓存与分时缓存,下次进入详情或点「刷新」时重新请求
// (本地已落盘的历史不受影响,只会增量更新)。
func (s *QuoteStore) Invalidate(sym data.Symbol) {
	prefix := sym.Full() + "#"
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range s.klineSessAt {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(s.klineSessAt, k)
			delete(s.klineSession, k)
		}
	}
	delete(s.minuteCache, sym)
}

// klineLocalReader 归档可选实现:只读本地已存的 K 线(不发网络请求),用于点击切换周期时先秒出已有数据。
type klineLocalReader interface {
	Local(sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust) (data.KLineSeries, bool)
}

// LocalKLine 读取本地已存的日 / 周 / 月 K(归档里查过一次就存着,不必每次重新请求)。
func (s *QuoteStore) LocalKLine(sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust) (data.KLineSeries, bool) {
	if period.IsMinute() {
		return data.KLineSeries{}, false
	}
	s.mu.Lock()
	arc := s.archive
	s.mu.Unlock()
	if lr, ok := arc.(klineLocalReader); ok {
		if ser, ok := lr.Local(sym, period, adj); ok && len(ser.Bars) > 0 {
			return ser, true
		}
	}
	return data.KLineSeries{}, false
}

// minuteKLineTTL 分钟 K 线会话缓存有效期:交易中 15 秒,其余时间 30 分钟(收盘后数据不再变化)。
func (s *QuoteStore) minuteKLineTTL(sym data.Symbol) time.Duration {
	if s.IsActivelyTrading(sym) {
		return 15 * time.Second
	}
	return 30 * time.Minute
}

// SetArchive 注入全历史归档;eligible 判断标的是否由归档直接提供(A 股个股 / ETF / 指数)。
func (s *QuoteStore) SetArchive(a KLineArchive, eligible func(data.Symbol) bool) {
	s.mu.Lock()
	s.archive, s.archiveOK = a, eligible
	s.mu.Unlock()
}

// KLine 拉取 K 线。
func (s *QuoteStore) KLine(ctx context.Context, sym data.Symbol, period data.KLinePeriod) (data.KLineSeries, error) {
	s.mu.Lock()
	arc, ok := s.archive, s.archiveOK
	s.mu.Unlock()
	usable := arc != nil && !period.IsMinute()
	adj := data.KLineAdjustFrom(ctx)
	if usable && ok != nil && ok(sym) {
		// 归档拿不到(网络失败且本地无缓存)时回落到数据源,保证至少能看到最近一段。
		if ser, err := arc.Series(ctx, sym, period, adj); err == nil && len(ser.Bars) > 0 {
			return ser, nil
		}
	}
	r, err := s.router.KLine(ctx, sym, period)
	if err != nil {
		return data.KLineSeries{}, err
	}
	if usable && (ok == nil || !ok(sym)) {
		if merged, merr := arc.Merge(sym, period, adj, r.Value); merr == nil && len(merged.Bars) >= len(r.Value.Bars) {
			return merged, nil
		}
	}
	return r.Value, nil
}

// MinuteState 分时加载状态。
type MinuteState struct {
	Series  *data.MinuteSeries
	Loading bool
	Failed  bool
}

// KLineState K 线加载状态。
type KLineState struct {
	Series  *data.KLineSeries
	Loading bool
	Failed  bool
}

type minuteWatch struct {
	gen    uint64
	cancel context.CancelFunc
}

type klineWatch struct {
	gen    uint64
	cancel context.CancelFunc
}

var watchGen uint64

// WatchMinute 后台轮询分时;返回 stop 停止回调。
func (s *QuoteStore) WatchMinute(sym data.Symbol, tradingInterval time.Duration, onUpdate func(MinuteState)) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	gen := atomic.AddUint64(&watchGen, 1)
	s.mu.Lock()
	if old, ok := s.minuteWatches[sym]; ok {
		old.cancel()
	}
	s.minuteWatches[sym] = &minuteWatch{gen: gen, cancel: cancel}
	s.mu.Unlock()
	go s.runMinuteWatch(ctx, sym, tradingInterval, onUpdate)
	return func() {
		cancel()
		s.mu.Lock()
		if w, ok := s.minuteWatches[sym]; ok && w.gen == gen {
			delete(s.minuteWatches, sym)
		}
		s.mu.Unlock()
	}
}

func (s *QuoteStore) runMinuteWatch(ctx context.Context, sym data.Symbol, tradingInterval time.Duration, onUpdate func(MinuteState)) {
	if onUpdate == nil {
		return
	}
	if tradingInterval < 10*time.Second {
		tradingInterval = 10 * time.Second
	}
	state := MinuteState{Loading: true}
	failures := 0
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		gotFresh := true
		if !s.power.Suspended() {
			series, ok := s.Minute(ctx, sym, 0)
			if ok {
				cp := series
				state.Series = &cp
				state.Failed = false
				failures = 0
			} else {
				gotFresh = false
				failures++
				if state.Series == nil {
					state.Failed = true
				}
			}
		}
		state.Loading = false
		onUpdate(state)
		if !gotFresh {
			backoff := time.Duration(min(1<<min(failures, 4), 20)) * time.Second
			_ = s.sleepCtx(ctx, backoff)
			continue
		}
		if sym.IsFuture() {
			if !s.IsActivelyTrading(sym) && state.Series != nil {
				return
			}
			stale := false
			if q, ok := s.Quote(sym); ok && !q.Time.IsZero() {
				stale = s.now().Sub(q.Time) > 30*time.Minute
			}
			wait := tradingInterval
			if stale {
				wait = 60 * time.Second
			}
			_ = s.sleepCtx(ctx, wait)
			continue
		}
		phase := s.clock.Phase(s.now())
		if phase == PhaseClosed && state.Series != nil {
			return
		}
		var wait time.Duration
		switch phase {
		case PhaseTrading:
			wait = tradingInterval
		case PhaseLunch:
			wait = 60 * time.Second
		default:
			wait = 30 * time.Second
		}
		_ = s.sleepCtx(ctx, wait)
	}
}

// WatchKLine 后台轮询 K 线;返回 stop。
func (s *QuoteStore) WatchKLine(sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust, tradingInterval time.Duration, onUpdate func(KLineState)) (stop func()) {
	key := sym.Full() + "#" + string(period) + "#" + string(adj)
	ctx, cancel := context.WithCancel(context.Background())
	gen := atomic.AddUint64(&watchGen, 1)
	s.mu.Lock()
	if old, ok := s.klineWatches[key]; ok {
		old.cancel()
	}
	s.klineWatches[key] = &klineWatch{gen: gen, cancel: cancel}
	s.mu.Unlock()
	go s.runKLineWatch(ctx, sym, period, adj, tradingInterval, onUpdate)
	return func() {
		cancel()
		s.mu.Lock()
		if w, ok := s.klineWatches[key]; ok && w.gen == gen {
			delete(s.klineWatches, key)
		}
		s.mu.Unlock()
	}
}

func (s *QuoteStore) runKLineWatch(ctx context.Context, sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust,
	tradingInterval time.Duration, onUpdate func(KLineState)) {
	if onUpdate == nil {
		return
	}
	cacheKey := sym.Full() + "#" + string(period) + "#" + string(adj)
	state := KLineState{}
	s.mu.Lock()
	sess, hasSess := s.klineSession[cacheKey]
	sessAt := s.klineSessAt[cacheKey]
	s.mu.Unlock()
	if hasSess {
		cp := sess
		state.Series = &cp
	} else if ser, ok := s.LocalKLine(sym, period, adj); ok {
		// 本地已经存过的历史(日 / 周 / 月):先把它显示出来,再在后台增量刷新,点击不用等网络。
		cp := ser
		state.Series = &cp
	}
	state.Loading = state.Series == nil
	if state.Series != nil {
		onUpdate(state) // 立即显示已有数据,不等第一次网络请求
	}
	// 分钟 K 在有效期内的会话缓存视为新鲜:不重复请求。
	fresh := hasSess && period.IsMinute() && s.now().Sub(sessAt) < s.minuteKLineTTL(sym)
	failures := 0
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		gotFresh := true
		changed := state.Loading
		if !s.power.Suspended() && !fresh {
			series, err := s.KLine(data.WithKLineAdjust(ctx, adj), sym, period)
			if err == nil {
				s.mu.Lock()
				s.klineSession[cacheKey] = series
				s.klineSessAt[cacheKey] = s.now()
				s.mu.Unlock()
				cp := series
				if state.Series == nil || !sameKLine(*state.Series, cp) || state.Failed {
					changed = true
				}
				state.Series = &cp
				state.Failed = false
				failures = 0
			} else {
				gotFresh = false
				failures++
				if state.Series == nil {
					state.Failed = true
					changed = true
				}
			}
		}
		fresh = false
		state.Loading = false
		if changed || state.Series == nil {
			onUpdate(state) // 数据没变化就不通知界面,避免白白重算指标和重绘图表
		}
		if !gotFresh {
			backoff := time.Duration(min(1<<min(failures, 4), 20)) * time.Second
			_ = s.sleepCtx(ctx, backoff)
			continue
		}
		if !s.IsActivelyTrading(sym) && state.Series != nil {
			return
		}
		if tradingInterval <= 0 {
			tradingInterval = 60 * time.Second
		}
		_ = s.sleepCtx(ctx, tradingInterval)
	}
}

// sameKLine 两份 K 线是否一样(根数、首尾两根完全相同即视为没变化)。
func sameKLine(a, b data.KLineSeries) bool {
	if len(a.Bars) != len(b.Bars) || a.Source != b.Source || a.Adjust != b.Adjust || a.Period != b.Period {
		return false
	}
	n := len(a.Bars)
	if n == 0 {
		return true
	}
	return a.Bars[0] == b.Bars[0] && a.Bars[n-1] == b.Bars[n-1] && a.Bars[n/2] == b.Bars[n/2]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
