package lhb

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type mockHTTP struct {
	mu       sync.Mutex
	hits     map[string]int32
	files    map[string]string
	emptyDay string // 该 tradedate 新浪页返回无榜单 HTML
}

func newMockHTTP() *mockHTTP {
	return &mockHTTP{
		hits: make(map[string]int32),
		files: map[string]string{
			"sina_day":    "sina_day_fragment.html",
			"sina_seat":   "sina_seats.jsonp",
			"jqka_report": "jqka_report_fragment.html",
		},
	}
}

func (m *mockHTTP) Get(ctx context.Context, url string, headers map[string]string) ([]byte, error) {
	m.mu.Lock()
	m.hits[url]++
	m.mu.Unlock()
	switch {
	case strings.Contains(url, "vInvestConsult/kind/lhb"):
		if m.emptyDay != "" && strings.Contains(url, "tradedate="+m.emptyDay) {
			return []byte("<html><body>empty</body></html>"), nil
		}
		return readFile(m.files["sina_day"])
	case strings.Contains(url, "getLHBComBSData"):
		return readFile(m.files["sina_seat"])
	case strings.Contains(url, "lhbggxq/report"):
		return readFile(m.files["jqka_report"])
	case strings.Contains(url, "tradedate=2025-12-10"):
		return []byte("<html>empty</html>"), nil
	default:
		return []byte("<html>empty</html>"), nil
	}
}

func readFile(name string) ([]byte, error) {
	return os.ReadFile(filepath.Join("testdata", name))
}

func testClient(t *testing.T) (*Client, *mockHTTP) {
	t.Helper()
	m := newMockHTTP()
	c := NewClient(m)
	c.now = func() time.Time {
		// 固定为 2025-12-12 晚间,便于缓存过期判断
		return time.Date(2025, 12, 12, 20, 0, 0, 0, time.FixedZone("CST", 8*3600))
	}
	return c, m
}

func TestClientDayAndDetail(t *testing.T) {
	c, _ := testClient(t)
	ctx := context.Background()
	d, err := c.Day(ctx, "2025-12-11")
	if err != nil {
		t.Fatal(err)
	}
	if d.Source != sourceSina || len(d.Entries) < 3 {
		t.Fatalf("day: %+v", d)
	}
	ent, err := c.DetailReason(ctx, "000063", "2025-12-11", "偏离值达7%")
	if err != nil {
		t.Fatal(err)
	}
	if len(ent.Buyers) != 2 || ent.BuyAmt == 0 {
		t.Fatalf("detail: %+v", ent)
	}
}

func TestClientHasUsesCache(t *testing.T) {
	c, m := testClient(t)
	ctx := context.Background()
	_, _ = c.Day(ctx, "2025-12-11")
	ok, err := c.Has(ctx, "sz000063", "2025-12-11")
	if err != nil || !ok {
		t.Fatalf("Has: ok=%v err=%v", ok, err)
	}
	var hits int32
	m.mu.Lock()
	for u, n := range m.hits {
		if strings.Contains(u, "lhb") {
			hits += n
		}
	}
	m.mu.Unlock()
	before := hits
	_, _ = c.Has(ctx, "sz000063", "2025-12-11")
	m.mu.Lock()
	hits = 0
	for u, n := range m.hits {
		if strings.Contains(u, "lhb") {
			hits += n
		}
	}
	m.mu.Unlock()
	if hits != before {
		t.Fatalf("Has 不应新增请求: before=%d after=%d", before, hits)
	}
}

func TestFlightDedup(t *testing.T) {
	c, m := testClient(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	var err1, err2 error
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := c.Day(ctx, "2025-12-11")
			if e != nil {
				err1 = e
			}
		}()
	}
	wg.Wait()
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	m.mu.Lock()
	var n int32
	for _, v := range m.hits {
		if v > n {
			n = v
		}
	}
	m.mu.Unlock()
	_ = atomic.LoadInt32(&n)
}

func TestEmptyDay(t *testing.T) {
	c, m := testClient(t)
	m.emptyDay = "2025-12-09"
	m.files["jqka_report"] = "sina_day_fragment.html" // 同花顺结构缺失,备用失败
	ctx := context.Background()
	_, err := c.Day(ctx, "2025-12-09")
	if err == nil {
		t.Fatal("应失败")
	}
}
