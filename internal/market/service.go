package market

import (
	"context"
	"fmt"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// Service 市场看板数据服务(缓存、去重、限流)。
type Service struct {
	http data.HTTPClient
	now  func() time.Time
	cli  *sinaClient

	tradingTTL   time.Duration
	breadthCache *ttlCache[Breadth]
	hqRowsCache  *ttlCache[[]quoteLite]
	flowCache    *ttlCache[MarketFlow]
	sectorCache  *ttlCache[SectorFlows]
	rankCache    *ttlCache[StockFlowRank]
	stockCache   *ttlCache[StockFlow]

	flight *callGroup
	lim    *limiter
}

// NewService 构造 market 服务。tradingTTL 默认 45s。
func NewService(h data.HTTPClient, now func() time.Time) *Service {
	if now == nil {
		now = func() time.Time { return chinatime.In(time.Now()) }
	}
	return &Service{
		http:         h,
		now:          now,
		cli:          &sinaClient{http: h},
		tradingTTL:   45 * time.Second,
		breadthCache: newTTLCache[Breadth](),
		hqRowsCache:  newTTLCache[[]quoteLite](),
		flowCache:    newTTLCache[MarketFlow](),
		sectorCache:  newTTLCache[SectorFlows](),
		rankCache:    newTTLCache[StockFlowRank](),
		stockCache:   newTTLCache[StockFlow](),
		flight:       newCallGroup(),
		lim:          newLimiter(8),
	}
}

// SetTradingTTL 设置交易时段缓存 TTL(建议 30–60 秒)。
func (s *Service) SetTradingTTL(d time.Duration) {
	if d > 0 {
		s.tradingTTL = d
	}
}

func (s *Service) cacheTTL(trading bool) time.Duration {
	if trading {
		return s.tradingTTL
	}
	return 0
}

func (s *Service) sticky(trading bool) bool { return !trading }

func (s *Service) ts() time.Time { return s.now() }

// Breadth 市场广度;trading 为 false 时收盘后只拉一次并长期缓存。
func (s *Service) Breadth(ctx context.Context, trading bool) (Breadth, error) {
	return s.hqMarket(ctx, trading)
}

// LimitPools 涨停 / 跌停 / 炸板池;与 Breadth 复用同一次全市场抓取与缓存。
func (s *Service) LimitPools(ctx context.Context, trading bool) (LimitPools, error) {
	rows, b, err := s.hqRows(ctx, trading)
	if err != nil {
		return LimitPools{}, err
	}
	out := BuildLimitPools(rows, b.UpdatedAt)
	return out, nil
}

func (s *Service) hqMarket(ctx context.Context, trading bool) (Breadth, error) {
	b, _, err := s.hqMarketData(ctx, trading)
	return b, err
}

func (s *Service) hqRows(ctx context.Context, trading bool) ([]quoteLite, Breadth, error) {
	b, rows, err := s.hqMarketData(ctx, trading)
	return rows, b, err
}

func (s *Service) hqMarketData(ctx context.Context, trading bool) (Breadth, []quoteLite, error) {
	key := "breadth"
	if v, ok := s.breadthCache.get(key, s.ts()); ok {
		if rows, ok2 := s.hqRowsCache.get(key, s.ts()); ok2 {
			return v, rows, nil
		}
	}
	pair, err := doShared(s.flight, flightKey(key), func() (hqMarketBundle, error) {
		if v, ok := s.breadthCache.get(key, s.ts()); ok {
			if rows, ok2 := s.hqRowsCache.get(key, s.ts()); ok2 {
				return hqMarketBundle{b: v, rows: rows}, nil
			}
		}
		s.lim.acquire()
		defer s.lim.release()
		b, rows, err := s.cli.fetchHQSnapshot(ctx, s.ts())
		if err != nil {
			return hqMarketBundle{}, err
		}
		ttl := s.cacheTTL(trading)
		stick := s.sticky(trading)
		s.breadthCache.set(key, b, ttl, s.ts(), stick)
		s.hqRowsCache.set(key, rows, ttl, s.ts(), stick)
		return hqMarketBundle{b: b, rows: rows}, nil
	})
	return pair.b, pair.rows, err
}

type hqMarketBundle struct {
	b    Breadth
	rows []quoteLite
}

// StockFlow 个股/ETF 资金流向。
func (s *Service) StockFlow(ctx context.Context, sym data.Symbol) (StockFlow, error) {
	if !SupportsStockFlow(sym) {
		return StockFlow{}, ErrUnsupported
	}
	key := "sf:" + sym.Full()
	if v, ok := s.stockCache.get(key, s.ts()); ok {
		return v, nil
	}
	return doShared(s.flight, flightKey(key), func() (StockFlow, error) {
		s.lim.acquire()
		defer s.lim.release()
		f, err := s.cli.fetchStockFlow(ctx, sym, s.ts())
		if err != nil {
			return StockFlow{}, err
		}
		s.stockCache.set(key, f, s.tradingTTL, s.ts(), false)
		return f, nil
	})
}

// SectorFlows 板块资金榜。
func (s *Service) SectorFlows(ctx context.Context, kind SectorKind, dir FlowDirection, n int) (SectorFlows, error) {
	key := sectorKey(kind, dir, n)
	if v, ok := s.sectorCache.get(key, s.ts()); ok {
		return v, nil
	}
	return doShared(s.flight, flightKey(key), func() (SectorFlows, error) {
		s.lim.acquire()
		defer s.lim.release()
		out, err := s.cli.fetchSectorFlows(ctx, kind, dir, n, s.ts())
		if err != nil {
			return SectorFlows{}, err
		}
		s.sectorCache.set(key, out, s.tradingTTL, s.ts(), false)
		return out, nil
	})
}

func sectorKey(kind SectorKind, dir FlowDirection, n int) string {
	return fmt.Sprintf("sec:%d:%d:%d", kind, dir, n)
}

func itoa(n int) string {
	if n <= 0 {
		return "6"
	}
	buf := []byte{}
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf)
}

// StockFlowRank 个股主力资金榜(已剔除 ETF)。
func (s *Service) StockFlowRank(ctx context.Context, dir FlowDirection, n int) (StockFlowRank, error) {
	key := fmt.Sprintf("rank:%d:%s", dir, itoa(n))
	if v, ok := s.rankCache.get(key, s.ts()); ok {
		return v, nil
	}
	return doShared(s.flight, flightKey(key), func() (StockFlowRank, error) {
		s.lim.acquire()
		defer s.lim.release()
		out, err := s.cli.fetchStockRank(ctx, dir, n, s.ts())
		if err != nil {
			return StockFlowRank{}, err
		}
		s.rankCache.set(key, out, s.tradingTTL, s.ts(), false)
		return out, nil
	})
}

// MarketFlow 全市场主力资金(行业合计)。
func (s *Service) MarketFlow(ctx context.Context) (MarketFlow, error) {
	key := "mflow"
	if v, ok := s.flowCache.get(key, s.ts()); ok {
		return v, nil
	}
	return doShared(s.flight, flightKey(key), func() (MarketFlow, error) {
		s.lim.acquire()
		defer s.lim.release()
		out, err := s.cli.fetchMarketFlow(ctx, s.ts())
		if err != nil {
			return MarketFlow{}, err
		}
		s.flowCache.set(key, out, s.tradingTTL, s.ts(), false)
		return out, nil
	})
}

// Snapshot 一次取回看板模块;各子模块独立错误。
func (s *Service) Snapshot(ctx context.Context, opt SnapshotOpts) Snapshot {
	if opt.SectorTop <= 0 {
		opt.SectorTop = 6
	}
	if opt.StockRankTop <= 0 {
		opt.StockRankTop = 6
	}
	var snap Snapshot
	if opt.IncludeBreadth {
		b, err := s.Breadth(ctx, opt.Trading)
		snap.Breadth = ModuleResult[Breadth]{Value: b, Err: err, UpdatedAt: b.UpdatedAt}
	}
	if !opt.IncludeFlows {
		return snap
	}
	mf, err := s.MarketFlow(ctx)
	snap.MarketFlow = ModuleResult[MarketFlow]{Value: mf, Err: err, UpdatedAt: mf.UpdatedAt}

	wrap := func(kind SectorKind, dir FlowDirection, slot *ModuleResult[SectorFlows]) {
		v, e := s.SectorFlows(ctx, kind, dir, opt.SectorTop)
		*slot = ModuleResult[SectorFlows]{Value: v, Err: e, UpdatedAt: v.UpdatedAt}
	}
	wrap(SectorIndustry, FlowIn, &snap.SectorIndIn)
	wrap(SectorIndustry, FlowOut, &snap.SectorIndOut)
	wrap(SectorConcept, FlowIn, &snap.SectorConIn)
	wrap(SectorConcept, FlowOut, &snap.SectorConOut)

	sin, e1 := s.StockFlowRank(ctx, FlowIn, opt.StockRankTop)
	snap.StockIn = ModuleResult[StockFlowRank]{Value: sin, Err: e1, UpdatedAt: sin.UpdatedAt}
	sout, e2 := s.StockFlowRank(ctx, FlowOut, opt.StockRankTop)
	snap.StockOut = ModuleResult[StockFlowRank]{Value: sout, Err: e2, UpdatedAt: sout.UpdatedAt}
	return snap
}
