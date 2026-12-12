package news

import (
	"context"
	"errors"
	"sync"
	"time"
)

// SourceHealth 单源一次轮询结果。
type SourceHealth struct {
	OK      bool
	LastOK  time.Time
	Err     string
	Latency time.Duration
	Count   int
}

// Poller 多源轮询器。
type Poller struct {
	fetchers map[SourceID]Fetcher
	store    *Store
	matcher  func() *Matcher
	enabled  func() map[SourceID]bool
	now      func() time.Time

	mu      sync.Mutex
	health  map[SourceID]SourceHealth
	Seeded  bool
	backoff time.Duration
}

// NewPoller 构造轮询器。
func NewPoller(
	fetchers map[SourceID]Fetcher,
	store *Store,
	matcher func() *Matcher,
	enabled func() map[SourceID]bool,
	now func() time.Time,
) *Poller {
	if now == nil {
		now = time.Now
	}
	return &Poller{
		fetchers: fetchers,
		store:    store,
		matcher:  matcher,
		enabled:  enabled,
		now:      now,
		health:   make(map[SourceID]SourceHealth),
		backoff:  time.Second,
	}
}

// Poll 并发拉取各启用源;单源失败不影响其它;首次成功轮询只入库不计新增。
func (p *Poller) Poll(ctx context.Context) (added []Item, health map[SourceID]SourceHealth, err error) {
	en := p.enabledSources()
	type result struct {
		id    SourceID
		items []Item
		h     SourceHealth
	}
	ch := make(chan result, len(en))
	var wg sync.WaitGroup
	for id, on := range en {
		if !on {
			continue
		}
		f := p.fetchers[id]
		if f == nil {
			continue
		}
		wg.Add(1)
		go func(id SourceID, f Fetcher) {
			defer wg.Done()
			start := time.Now()
			items, e := f.Fetch(ctx, time.Time{}, 30)
			h := SourceHealth{Latency: time.Since(start)}
			if e != nil {
				h.Err = e.Error()
				ch <- result{id: id, h: h}
				return
			}
			h.OK = true
			h.LastOK = p.now()
			h.Count = len(items)
			ch <- result{id: id, items: items, h: h}
		}(id, f)
	}
	wg.Wait()
	close(ch)

	var batch []Item
	localHealth := make(map[SourceID]SourceHealth)
	var fails int
	var oks int
	for r := range ch {
		localHealth[r.id] = r.h
		if r.h.OK {
			oks++
			batch = append(batch, r.items...)
		} else {
			fails++
		}
	}
	p.mu.Lock()
	for k, v := range localHealth {
		if v.OK {
			p.health[k] = v
		} else {
			prev := p.health[k]
			prev.Err = v.Err
			prev.Latency = v.Latency
			prev.OK = false
			p.health[k] = prev
		}
	}
	seeded := p.Seeded
	if oks > 0 && !seeded {
		p.Seeded = true
	}
	if oks == 0 && fails > 0 {
		p.backoff = minBackoff(p.backoff*2, 5*time.Minute)
	} else if oks > 0 {
		p.backoff = time.Second
	}
	p.mu.Unlock()

	batch = p.enrich(batch)
	added = p.store.Merge(batch)
	if !seeded && oks > 0 {
		added = nil
	}
	if oks == 0 && fails > 0 {
		return added, cloneHealth(p.health), ErrAllSourcesFailed
	}
	return added, cloneHealth(localHealth), nil
}

func (p *Poller) enrich(items []Item) []Item {
	if p.matcher == nil {
		return items
	}
	m := p.matcher()
	if m == nil {
		return items
	}
	out := make([]Item, len(items))
	for i, it := range items {
		it.Stocks = mergeStockLists(it.Stocks, m.Match(it.Title+it.Content))
		out[i] = it
	}
	return out
}

func (p *Poller) enabledSources() map[SourceID]bool {
	if p.enabled != nil {
		m := p.enabled()
		if m != nil {
			return m
		}
	}
	out := make(map[SourceID]bool, len(AllSources))
	for _, id := range AllSources {
		out[id] = true
	}
	return out
}

// Run 按 interval 循环轮询;active 为 false 时跳过请求;错误指数退避(最大 5 分钟)。
func (p *Poller) Run(
	ctx context.Context,
	interval func() time.Duration,
	active func() bool,
	onAdded func(added []Item),
) {
	for {
		if ctx.Err() != nil {
			return
		}
		if active != nil && !active() {
			if !sleepCtx(ctx, 2*time.Second) {
				return
			}
			continue
		}
		added, _, err := p.Poll(ctx)
		if onAdded != nil && len(added) > 0 {
			onAdded(added)
		}
		wait := time.Second
		if interval != nil {
			if d := interval(); d > 0 {
				wait = d
			}
		}
		if err != nil {
			p.mu.Lock()
			bo := p.backoff
			p.mu.Unlock()
			if bo > wait {
				wait = bo
			}
		}
		if !sleepCtx(ctx, wait) {
			return
		}
	}
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func minBackoff(a, b time.Duration) time.Duration {
	if a > b {
		return b
	}
	return a
}

func cloneHealth(m map[SourceID]SourceHealth) map[SourceID]SourceHealth {
	out := make(map[SourceID]SourceHealth, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// SetCLSEnabled 在运行时开关财联社 Fetcher(若存在)。
func SetCLSEnabled(fetchers map[SourceID]Fetcher, on bool) {
	f, ok := fetchers[SourceCLS]
	if !ok {
		return
	}
	if c, ok := f.(*clsFetcher); ok {
		c.enabled = on
	}
}

// Health 返回最近一次各源健康状态副本。
func (p *Poller) Health() map[SourceID]SourceHealth {
	p.mu.Lock()
	defer p.mu.Unlock()
	return cloneHealth(p.health)
}

// ErrAllSourcesFailed 本轮轮询全部源失败。
var ErrAllSourcesFailed = errors.New("news: 全部快讯源失败")
