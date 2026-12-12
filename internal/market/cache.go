package market

import (
	"sync"
	"time"
)

type cacheEntry[T any] struct {
	val       T
	expiresAt time.Time
	sticky    bool // 盘后长效缓存
}

type ttlCache[T any] struct {
	mu sync.Mutex
	m  map[string]cacheEntry[T]
}

func newTTLCache[T any]() *ttlCache[T] {
	return &ttlCache[T]{m: make(map[string]cacheEntry[T])}
}

func (c *ttlCache[T]) get(key string, now time.Time) (T, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok {
		var z T
		return z, false
	}
	if !e.sticky && now.After(e.expiresAt) {
		var z T
		return z, false
	}
	return e.val, true
}

func (c *ttlCache[T]) set(key string, val T, ttl time.Duration, now time.Time, sticky bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := cacheEntry[T]{val: val, sticky: sticky}
	if sticky {
		e.expiresAt = now.Add(365 * 24 * time.Hour)
	} else {
		e.expiresAt = now.Add(ttl)
	}
	c.m[key] = e
}

type flightKey string

type callGroup struct {
	mu sync.Mutex
	m  map[flightKey]*callState
}

type callState struct {
	done bool
	val  any
	err  error
	wg   sync.WaitGroup
}

func newCallGroup() *callGroup {
	return &callGroup{m: make(map[flightKey]*callState)}
}

func doShared[T any](g *callGroup, key flightKey, fn func() (T, error)) (T, error) {
	g.mu.Lock()
	if st, ok := g.m[key]; ok {
		g.mu.Unlock()
		st.wg.Wait()
		v, _ := st.val.(T)
		return v, st.err
	}
	st := &callState{}
	st.wg.Add(1)
	g.m[key] = st
	g.mu.Unlock()

	v, err := fn()
	st.val = v
	st.err = err
	st.done = true
	st.wg.Done()

	g.mu.Lock()
	delete(g.m, key)
	g.mu.Unlock()
	return v, err
}

type limiter struct {
	ch chan struct{}
}

func newLimiter(n int) *limiter {
	if n < 1 {
		n = 1
	}
	return &limiter{ch: make(chan struct{}, n)}
}

func (l *limiter) acquire() { l.ch <- struct{}{} }
func (l *limiter) release() { <-l.ch }
