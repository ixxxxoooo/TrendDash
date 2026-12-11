package core

import (
	"context"
	"sync"
	"time"
)

// Scheduler 行情刷新调度器。
type Scheduler struct {
	store        *QuoteStore
	interval     func() int
	hasConsumers func() bool
	watching     func() bool

	mu      sync.Mutex
	cancel  context.CancelFunc
	sleepFn func(context.Context, time.Duration) error
}

// NewScheduler 创建调度器。
func NewScheduler(store *QuoteStore, interval func() int, hasConsumers func() bool) *Scheduler {
	return &Scheduler{
		store:        store,
		interval:     interval,
		hasConsumers: hasConsumers,
		watching: func() bool {
			if store == nil || store.symbols == nil {
				return false
			}
			for _, sym := range store.symbols() {
				if sym.IsFuture() {
					return true
				}
			}
			return false
		},
		sleepFn: sleep,
	}
}

// Start 先立即刷新一次再进入循环。
func (s *Scheduler) Start() { s.Reschedule() }

// Stop 停止调度。
func (s *Scheduler) Stop() {
	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.mu.Unlock()
}

// Reschedule 状态变化后重新调度;会先取消旧循环。
func (s *Scheduler) Reschedule() {
	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.mu.Unlock()
	go s.loop(ctx, true)
}

// RefreshOnDemand 界面唤起时的单次刷新(带节流)。
func (s *Scheduler) RefreshOnDemand() {
	if s.store == nil {
		return
	}
	go s.store.Refresh(context.Background(), ReasonManual)
}

func (s *Scheduler) loop(ctx context.Context, initial bool) {
	if initial && s.store != nil {
		s.store.Refresh(ctx, ReasonLaunch)
	}
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		now := s.store.now()
		st := s.store.Status()
		interval := 3
		if s.interval != nil {
			interval = s.interval()
		}
		consumers := true
		if s.hasConsumers != nil {
			consumers = s.hasConsumers()
		}
		suspended := s.store.power.Suspended()
		dec := Decide(now, s.store.clock, suspended, consumers, st.MarketClosedToday,
			interval, s.store.power.Conserving(), s.watching())
		if dec.Poll {
			label := formatIntervalLabel(dec.Wait)
			s.store.SetIntervalLabel(label)
			s.store.Refresh(ctx, ReasonTimer)
		} else {
			label := "待命"
			if suspended {
				label = "已暂停"
			} else if s.store.Phase() == PhaseClosed || st.MarketClosedToday {
				label = "休市"
			}
			s.store.SetIntervalLabel(label)
		}
		select {
		case <-ctx.Done():
			return
		case <-sleepChan(ctx, dec.Wait, s.sleepFn):
		}
	}
}

func formatIntervalLabel(d time.Duration) string {
	if d >= time.Minute {
		return fmtDurationMin(d)
	}
	sec := int(d / time.Second)
	if sec < 1 {
		sec = 1
	}
	return intStr(sec) + "s"
}

func fmtDurationMin(d time.Duration) string {
	m := int(d / time.Minute)
	if m < 1 {
		m = 1
	}
	return intStr(m) + "min"
}

func intStr(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func sleepChan(ctx context.Context, d time.Duration, fn func(context.Context, time.Duration) error) <-chan struct{} {
	ch := make(chan struct{})
	go func() {
		defer close(ch)
		_ = fn(ctx, d)
	}()
	return ch
}
