package history

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// Service 历史 K 线服务。
type Service struct {
	dir        string
	http       data.HTTPClient
	now        func() time.Time
	minGap     time.Duration
	refreshAge time.Duration

	cache  *memCache
	flight flightGroup

	mu    sync.RWMutex
	infos map[string]Info

	subsMu sync.Mutex
	subs   []func(data.Symbol, Info)
}

// NewService 构造历史服务。
func NewService(o Options) *Service {
	now := o.Now
	if now == nil {
		now = func() time.Time { return chinatime.In(time.Now()) }
	}
	gap := o.MinGap
	if gap == 0 {
		gap = defaultMinGap
	}
	age := o.RefreshAge
	if age == 0 {
		age = defaultRefreshAge
	}
	return &Service{
		dir: o.Dir, http: o.HTTP, now: now, minGap: gap, refreshAge: age,
		cache: newMemCache(), infos: make(map[string]Info),
	}
}

func symKey(sym data.Symbol) string { return sym.Full() }

func (s *Service) setInfo(sym data.Symbol, info Info) {
	key := symKey(sym)
	s.mu.Lock()
	s.infos[key] = info
	s.mu.Unlock()
	s.fire(sym, info)
}

func (s *Service) getInfo(sym data.Symbol) Info {
	s.mu.RLock()
	info := s.infos[symKey(sym)]
	s.mu.RUnlock()
	return info
}

func (s *Service) infoFromStore(sym data.Symbol, day *dayStore, base Info) Info {
	if day == nil || len(day.Dates) == 0 {
		return base
	}
	info := base
	info.Count = len(day.Dates)
	info.First = day.Dates[0]
	info.Last = day.Dates[len(day.Dates)-1]
	info.UpdatedAt = day.UpdatedAt
	info.Source = day.Source
	if info.State == StateIdle || info.State == 0 {
		info.State = StateOK
	}
	return info
}

func (s *Service) fire(sym data.Symbol, info Info) {
	s.subsMu.Lock()
	subs := append([]func(data.Symbol, Info){}, s.subs...)
	s.subsMu.Unlock()
	for _, fn := range subs {
		if fn == nil {
			continue
		}
		go fn(sym, info)
	}
}

// Info 返回标的状态。
func (s *Service) Info(sym data.Symbol) Info {
	day, _ := s.loadLocal(sym)
	return s.infoFromStore(sym, day, s.getInfo(sym))
}

// Subscribe 订阅状态变化;返回取消函数。
func (s *Service) Subscribe(fn func(sym data.Symbol, info Info)) (cancel func()) {
	s.subsMu.Lock()
	s.subs = append(s.subs, fn)
	idx := len(s.subs) - 1
	s.subsMu.Unlock()
	return func() {
		s.subsMu.Lock()
		defer s.subsMu.Unlock()
		if idx < len(s.subs) {
			s.subs[idx] = nil
		}
	}
}

// Local 仅读本地缓存。
func (s *Service) Local(sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust) (data.KLineSeries, bool) {
	if period.IsMinute() {
		return data.KLineSeries{}, false
	}
	if !Eligible(sym) {
		return s.localMerged(sym, period)
	}
	day, _ := s.loadLocal(sym)
	if day == nil || len(day.Dates) == 0 {
		return data.KLineSeries{}, false
	}
	return s.seriesFromDaily(sym, period, adj, day), true
}

func (s *Service) localMerged(sym data.Symbol, period data.KLinePeriod) (data.KLineSeries, bool) {
	_, periods := s.loadLocal(sym)
	if periods == nil {
		return data.KLineSeries{}, false
	}
	ps, ok := periods[period]
	if !ok || len(ps.Dates) == 0 {
		return data.KLineSeries{}, false
	}
	adj := data.KLineAdjust(ps.Adjust)
	if adj == "" {
		adj = data.AdjustNone
	}
	return data.KLineSeries{
		Symbol: sym, Period: period, Bars: ps.toBars(),
		Source: data.ProviderID(ps.Source), Decimals: sym.Kind().Decimals(), Adjust: adj,
	}, true
}

// Series 返回合并后的完整 K 线;必要时触发同步。
func (s *Service) Series(ctx context.Context, sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust) (data.KLineSeries, error) {
	if period.IsMinute() {
		return data.KLineSeries{}, errors.New("history: 不支持分钟 K")
	}
	if !Eligible(sym) {
		ser, ok := s.Local(sym, period, adj)
		if !ok {
			return data.KLineSeries{}, errors.New("history: 本地无缓存")
		}
		return ser, nil
	}
	day, _ := s.loadLocal(sym)
	if day == nil || len(day.Dates) == 0 {
		if err := s.Sync(ctx, sym, false); err != nil {
			day, _ = s.loadLocal(sym)
			if day == nil || len(day.Dates) == 0 {
				return data.KLineSeries{}, err
			}
		} else {
			day, _ = s.loadLocal(sym)
		}
	} else if s.needsIncremental(sym, day) {
		_ = s.incremental(ctx, sym, day)
		day, _ = s.loadLocal(sym)
	}
	ser := s.seriesFromDaily(sym, period, adj, day)
	info := s.Info(sym)
	if info.State == StateFailed && len(day.Dates) == 0 {
		return ser, errors.New(info.Err)
	}
	return ser, nil
}

func (s *Service) seriesFromDaily(sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust, day *dayStore) data.KLineSeries {
	bars := barsWithAdjust(day, adj)
	if period != data.PeriodDay {
		bars = aggregateKLine(bars, period)
	}
	outAdj := adj
	if outAdj == "" {
		outAdj = data.AdjustQFQ
	}
	return data.KLineSeries{
		Symbol: sym, Period: period, Bars: bars, Source: day.Source,
		Decimals: sym.Kind().Decimals(), Adjust: outAdj,
	}
}

func marketClosedFinal(now time.Time) bool {
	return chinatime.MinuteOfDay(now) >= 15*60
}

func (s *Service) needsIncremental(sym data.Symbol, day *dayStore) bool {
	_ = sym
	now := s.now()
	if day == nil || len(day.Dates) == 0 {
		return true
	}
	today := chinatime.DayString(now)
	if now.Sub(day.LastIncrAt) < s.refreshAge {
		if marketClosedFinal(now) && day.SyncedDay == today {
			return false
		}
		if !marketClosedFinal(now) {
			return false
		}
	}
	if marketClosedFinal(now) && day.SyncedDay == today {
		return false
	}
	return true
}

// Sync 手动全量/增量同步。
func (s *Service) Sync(ctx context.Context, sym data.Symbol, force bool) error {
	if !Eligible(sym) {
		return errors.New("history: 标的不支持全量同步")
	}
	_, err := s.flight.do(symKey(sym), func() (any, error) {
		return nil, s.syncOne(ctx, sym, force)
	})
	return err
}

func (s *Service) syncOne(ctx context.Context, sym data.Symbol, force bool) error {
	day, _ := s.loadLocal(sym)
	if !force && day != nil && len(day.Dates) > 0 {
		if !s.needsIncremental(sym, day) {
			return nil
		}
		return s.incremental(ctx, sym, day)
	}
	return s.fullSync(ctx, sym)
}

func (s *Service) fullSync(ctx context.Context, sym data.Symbol) error {
	s.setInfo(sym, Info{State: StateSyncing, Progress: 0.05, Source: ProviderJQKA})
	var jqkaErr error
	raw, err := fetchJQKAFull(ctx, s.http, sym, "00")
	if err == nil && raw != nil {
		qfq, err2 := fetchJQKAFull(ctx, s.http, sym, "01")
		if err2 == nil {
			applyJQKAFactors(raw, qfq)
		}
		raw.LastIncrAt = s.now()
		raw.SyncedDay = chinatime.DayString(s.now())
		if err := s.persistDaily(sym, raw); err != nil {
			return err
		}
		s.setInfo(sym, s.infoFromStore(sym, raw, Info{State: StateOK, Progress: 1, Source: ProviderJQKA}))
		return nil
	}
	jqkaErr = err
	s.setInfo(sym, Info{State: StateSyncing, Progress: 0.1, Source: data.ProviderTencent})
	opts := tencentFetchOpts{minGap: s.minGap}
	store, partial, err2 := fetchTencentBackfill(ctx, s.http, sym, s.now(), opts, func(done, total float64) {
		p := 0.1
		if total > 0 {
			p = 0.1 + 0.8*done/total
		}
		s.setInfo(sym, Info{State: StateSyncing, Progress: p, Source: data.ProviderTencent})
	})
	if store == nil || len(store.Dates) == 0 {
		msg := ""
		if err2 != nil {
			msg = err2.Error()
		} else if jqkaErr != nil {
			msg = jqkaErr.Error()
		}
		s.setInfo(sym, Info{State: StateFailed, Err: msg})
		if err2 != nil {
			return err2
		}
		return jqkaErr
	}
	store.LastIncrAt = s.now()
	store.SyncedDay = chinatime.DayString(s.now())
	_ = s.persistDaily(sym, store)
	if partial || err2 != nil {
		msg := ""
		if err2 != nil {
			msg = err2.Error()
		}
		s.setInfo(sym, s.infoFromStore(sym, store, Info{State: StatePartial, Progress: 1, Source: data.ProviderTencent, Err: msg}))
		return err2
	}
	s.setInfo(sym, s.infoFromStore(sym, store, Info{State: StateOK, Progress: 1}))
	return nil
}

func (s *Service) incremental(ctx context.Context, sym data.Symbol, day *dayStore) error {
	if day == nil {
		day, _ = s.loadLocal(sym)
	}
	if day == nil {
		return s.fullSync(ctx, sym)
	}
	s.setInfo(sym, s.infoFromStore(sym, day, Info{State: StateSyncing, Progress: 0.5}))
	none, qfq, err := fetchTencentIncremental(ctx, s.http, sym, incrementalBars)
	if err != nil {
		s.setInfo(sym, s.infoFromStore(sym, day, Info{State: StatePartial, Err: err.Error()}))
		return err
	}
	if factorMismatch(day, none, qfq) {
		raw0, err0 := fetchJQKAFull(ctx, s.http, sym, "00")
		raw1, err1 := fetchJQKAFull(ctx, s.http, sym, "01")
		if err0 == nil && err1 == nil {
			applyJQKAFactors(raw0, raw1)
			day = raw0
		} else {
			return s.fullSync(ctx, sym)
		}
	} else {
		mergeIncremental(day, none, qfq)
	}
	day.LastIncrAt = s.now()
	now := s.now()
	if marketClosedFinal(now) {
		day.SyncedDay = chinatime.DayString(now)
	}
	if err := s.persistDaily(sym, day); err != nil {
		return err
	}
	s.setInfo(sym, s.infoFromStore(sym, day, Info{State: StateOK, Progress: 1}))
	return nil
}

// Merge 合并非 Eligible 标的的路由器 K 线并落盘。
func (s *Service) Merge(sym data.Symbol, period data.KLinePeriod, adj data.KLineAdjust, fresh data.KLineSeries) (data.KLineSeries, error) {
	if period.IsMinute() {
		return data.KLineSeries{}, errors.New("history: 不支持分钟 K")
	}
	fresh.Adjust = adj
	local, _ := s.Local(sym, period, adj)
	merged := mergeSeries(sym, period, local, fresh)
	ps := periodFromBars(merged.Bars, merged.Source, merged.Adjust)
	if err := s.persistPeriod(sym, period, ps); err != nil {
		return merged, err
	}
	return merged, nil
}

// Clear 删除某标的本地文件与缓存。
func (s *Service) Clear(sym data.Symbol) error {
	path := s.filePath(sym)
	_ = os.Remove(path)
	s.cache.mu.Lock()
	delete(s.cache.daily, sym.Full())
	delete(s.cache.periods, sym.Full())
	s.cache.mu.Unlock()
	s.setInfo(sym, Info{State: StateIdle})
	return nil
}

// ClearAll 清空全部历史缓存。
func (s *Service) ClearAll() error {
	dir := filepath.Join(s.dir, "history")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	for _, e := range entries {
		_ = os.Remove(filepath.Join(dir, e.Name()))
	}
	s.cache.mu.Lock()
	s.cache.daily = make(map[string]*dayStore)
	s.cache.periods = make(map[string]map[data.KLinePeriod]*periodStore)
	s.cache.mu.Unlock()
	s.mu.Lock()
	s.infos = make(map[string]Info)
	s.mu.Unlock()
	return nil
}

// Stats 返回标的数量与磁盘占用字节。
func (s *Service) Stats() (symbols int, bytes int64) {
	dir := filepath.Join(s.dir, "history")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, 0
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		symbols++
		if st, err := e.Info(); err == nil {
			bytes += st.Size()
		}
	}
	return symbols, bytes
}
