package news

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type mockFetcher struct {
	id    SourceID
	fn    func(ctx context.Context, since time.Time, limit int) ([]Item, error)
	calls atomic.Int32
}

func (m *mockFetcher) ID() SourceID { return m.id }
func (m *mockFetcher) Fetch(ctx context.Context, since time.Time, limit int) ([]Item, error) {
	m.calls.Add(1)
	if m.fn != nil {
		return m.fn(ctx, since, limit)
	}
	return nil, nil
}

func TestPollerSeedNoAdded(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	s := tempStore(t, func() time.Time { return now })
	f := map[SourceID]Fetcher{
		SourceSina: &mockFetcher{id: SourceSina, fn: func(ctx context.Context, since time.Time, limit int) ([]Item, error) {
			return []Item{{ID: "sina:1", Sources: []SourceID{SourceSina}, Time: now, Content: "x"}}, nil
		}},
	}
	p := NewPoller(f, s, nil, nil, func() time.Time { return now })
	added, _, err := p.Poll(context.Background())
	if err != nil || len(added) != 0 || !p.Seeded {
		t.Fatalf("seed added=%v err=%v seeded=%v", added, err, p.Seeded)
	}
	f[SourceSina] = &mockFetcher{id: SourceSina, fn: func(ctx context.Context, since time.Time, limit int) ([]Item, error) {
		return []Item{{ID: "sina:2", Sources: []SourceID{SourceSina}, Time: now.Add(time.Minute), Content: "y"}}, nil
	}}
	added, _, err = p.Poll(context.Background())
	if err != nil || len(added) != 1 {
		t.Fatalf("second added=%v err=%v", added, err)
	}
}

func TestPollerPartialFailure(t *testing.T) {
	now := time.Now()
	s := tempStore(t, func() time.Time { return now })
	p := NewPoller(map[SourceID]Fetcher{
		SourceSina: &mockFetcher{id: SourceSina, fn: func(ctx context.Context, since time.Time, limit int) ([]Item, error) {
			return []Item{{ID: "sina:2", Sources: []SourceID{SourceSina}, Time: now, Content: "ok"}}, nil
		}},
		SourceCLS: &mockFetcher{id: SourceCLS, fn: func(ctx context.Context, since time.Time, limit int) ([]Item, error) {
			return nil, errors.New("fail")
		}},
	}, s, nil, func() map[SourceID]bool {
		return map[SourceID]bool{SourceSina: true, SourceCLS: true}
	}, func() time.Time { return now })
	p.Seeded = true
	added, health, err := p.Poll(context.Background())
	if err != nil || len(added) != 1 || !health[SourceSina].OK || health[SourceCLS].OK {
		t.Fatalf("added=%v err=%v health=%+v", added, err, health)
	}
}

func TestPollerBackoffOnFail(t *testing.T) {
	now := time.Now()
	s := tempStore(t, func() time.Time { return now })
	p := NewPoller(map[SourceID]Fetcher{
		SourceSina: &mockFetcher{id: SourceSina, fn: func(ctx context.Context, since time.Time, limit int) ([]Item, error) {
			return nil, errors.New("x")
		}},
	}, s, nil, nil, func() time.Time { return now })
	_, _, _ = p.Poll(context.Background())
	p.mu.Lock()
	b1 := p.backoff
	p.mu.Unlock()
	_, _, _ = p.Poll(context.Background())
	p.mu.Lock()
	b2 := p.backoff
	p.mu.Unlock()
	if b2 <= b1 || b2 > 5*time.Minute {
		t.Fatalf("backoff %v -> %v", b1, b2)
	}
}

func TestPollerAllFail(t *testing.T) {
	now := time.Now()
	s := tempStore(t, func() time.Time { return now })
	p := NewPoller(map[SourceID]Fetcher{
		SourceSina: &mockFetcher{id: SourceSina, fn: func(ctx context.Context, since time.Time, limit int) ([]Item, error) {
			return nil, errors.New("x")
		}},
	}, s, nil, nil, func() time.Time { return now })
	_, _, err := p.Poll(context.Background())
	if !errors.Is(err, ErrAllSourcesFailed) {
		t.Fatal(err)
	}
}

func TestPollerRunCancel(t *testing.T) {
	now := time.Now()
	s := tempStore(t, func() time.Time { return now })
	var calls atomic.Int32
	p := NewPoller(map[SourceID]Fetcher{
		SourceSina: &mockFetcher{id: SourceSina, fn: func(ctx context.Context, since time.Time, limit int) ([]Item, error) {
			calls.Add(1)
			return nil, nil
		}},
	}, s, nil, nil, func() time.Time { return now })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		p.Run(ctx, func() time.Duration { return 5 * time.Millisecond }, func() bool { return true }, nil)
		close(done)
	}()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestPollerConcurrentSafe(t *testing.T) {
	now := time.Now()
	s := tempStore(t, func() time.Time { return now })
	p := NewPoller(map[SourceID]Fetcher{
		SourceSina: &mockFetcher{id: SourceSina, fn: func(ctx context.Context, since time.Time, limit int) ([]Item, error) {
			return []Item{{ID: "sina:9", Sources: []SourceID{SourceSina}, Time: now, Content: "c"}}, nil
		}},
	}, s, nil, nil, func() time.Time { return now })
	p.Seeded = true
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _ = p.Poll(context.Background())
		}()
	}
	wg.Wait()
}
