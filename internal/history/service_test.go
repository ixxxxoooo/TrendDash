package history

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestServiceJQKAFullAndPersist(t *testing.T) {
	body := fixtureBytes(t, "jqka_600519_tail.js")
	var fullSync atomic.Int32
	h := &mockHTTP{fn: func(url string) ([]byte, error) {
		if strings.Contains(url, "10jqka") && strings.Contains(url, "/all.js") {
			if n := fullSync.Add(1); n == 1 {
				// 第一次进入全量同步
			} else if n > 2 {
				t.Fatal("并发全量应只跑一轮 00/01")
			}
			return body, nil
		}
		return tencentIncrementalJSON(mustSym(t, "sh600519")), nil
	}}
	now := time.Date(2025, 3, 15, 16, 0, 0, 0, chinatime.Zone)
	s := tempService(t, h, func() time.Time { return now })
	sym := mustSym(t, "sh600519")
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.Series(ctx, sym, data.PeriodDay, data.AdjustQFQ)
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if fullSync.Load() < 2 {
		t.Fatalf("同花顺 00/01 未齐 %d", fullSync.Load())
	}
	ser, ok := s.Local(sym, data.PeriodDay, data.AdjustNone)
	if !ok || len(ser.Bars) == 0 {
		t.Fatal()
	}
	if n, _ := s.Stats(); n != 1 {
		t.Fatalf("stats %d", n)
	}
}

func tencentIncrementalJSON(sym data.Symbol) []byte {
	return tencentJSON(sym, "day", [][]any{{"2025-03-14", 1, 2, 3, 0.5, 1}})
}

func TestServiceCorruptFile(t *testing.T) {
	s := tempService(t, &mockHTTP{}, func() time.Time { return time.Now() })
	sym := mustSym(t, "sh600519")
	path := s.filePath(sym)
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte("not-gzip"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, ok := s.Local(sym, data.PeriodDay, data.AdjustNone)
	if ok {
		t.Fatal("损坏文件应视为无数据")
	}
}

func TestSubscribeAndInfo(t *testing.T) {
	body := fixtureBytes(t, "jqka_600519_tail.js")
	h := &mockHTTP{fn: func(url string) ([]byte, error) {
		if strings.Contains(url, "10jqka") {
			return body, nil
		}
		return nil, data.ErrEmptyResponse
	}}
	s := tempService(t, h, func() time.Time { return time.Date(2025, 3, 15, 16, 0, 0, 0, chinatime.Zone) })
	sym := mustSym(t, "sh600519")
	ch := make(chan State, 8)
	_ = s.Subscribe(func(_ data.Symbol, info Info) { ch <- info.State })
	_ = s.Sync(context.Background(), sym, true)
	timeout := time.After(2 * time.Second)
	for {
		select {
		case st := <-ch:
			if st == StateOK {
				return
			}
		case <-timeout:
			t.Fatal("未收到 OK")
		}
	}
}

func TestServiceMergeFuture(t *testing.T) {
	s := tempService(t, &mockHTTP{}, func() time.Time { return time.Now() })
	sym := data.Symbol{Market: data.MarketFuture, Code: "113.cum"}
	f1 := data.KLineSeries{Bars: []data.KLineBar{{Date: "2025-01-01", Close: 1}}}
	out, err := s.Merge(sym, data.PeriodDay, data.AdjustNone, f1)
	if err != nil || len(out.Bars) != 1 {
		t.Fatal(err)
	}
	f2 := data.KLineSeries{Bars: []data.KLineBar{{Date: "2025-01-02", Close: 2}}}
	out, err = s.Merge(sym, data.PeriodDay, data.AdjustNone, f2)
	if err != nil || len(out.Bars) != 2 {
		t.Fatal(out.Bars)
	}
	ser, ok := s.Local(sym, data.PeriodDay, data.AdjustNone)
	if !ok || len(ser.Bars) != 2 {
		t.Fatal()
	}
}

func TestNeedsIncrementalFresh(t *testing.T) {
	s := tempService(t, &mockHTTP{}, func() time.Time {
		return time.Date(2025, 3, 15, 16, 0, 0, 0, chinatime.Zone)
	})
	day := &dayStore{
		Dates: []string{"2025-03-14"}, Close: []float64{1}, Factor: []float64{1},
		LastIncrAt: time.Date(2025, 3, 15, 15, 59, 0, 0, chinatime.Zone),
		SyncedDay:  "2025-03-15",
	}
	if s.needsIncremental(mustSym(t, "sh600519"), day) {
		t.Fatal("收盘后已同步应新鲜")
	}
}
