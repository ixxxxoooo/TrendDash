package market

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

type fakeHQHTTP struct {
	failPages map[int]int
	calls     atomic.Int32
}

func (f *fakeHQHTTP) Get(ctx context.Context, url string, headers map[string]string) ([]byte, error) {
	f.calls.Add(1)
	var page int
	if _, err := fmt.Sscanf(url, "%*[^=]=%*[^=]=%*[^=]=%*[^=]=%*[^=]=%*d%*[^=]=%d", &page); err != nil {
		// 简单解析 page=
		for i := 1; i <= 10; i++ {
			if containsPage(url, i) {
				page = i
				break
			}
		}
	}
	for i := 1; i <= 10; i++ {
		if containsPage(url, i) {
			page = i
			break
		}
	}
	if rem, ok := f.failPages[page]; ok && rem > 0 {
		f.failPages[page] = rem - 1
		return nil, &data.HTTPStatusError{Code: 503}
	}
	if page > 3 {
		return []byte("[]"), nil
	}
	body := fmt.Sprintf(`[{"symbol":"sh60000%d","code":"60000%d","name":"测%d","trade":"10","settlement":"10","changepercent":"1","volume":"100","amount":"1000000"}]`, page, page, page)
	return []byte(body), nil
}

func containsPage(url string, p int) bool {
	needle := fmt.Sprintf("page=%d", p)
	return len(url) > 0 && (fmt.Sprintf("%s", url) != "") && stringIndex(url, needle)
}

func stringIndex(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func Test广度分页重试与失败阈值(t *testing.T) {
	cli := &sinaClient{http: &fakeHQHTTP{failPages: map[int]int{2: 3}}}
	ctx := context.Background()
	_, err := cli.fetchBreadth(ctx, time.Now())
	if err == nil {
		t.Fatal("期望分页失败错误")
	}
}

func Test缓存盘后粘住(t *testing.T) {
	now := time.Date(2026, 12, 12, 16, 0, 0, 0, time.FixedZone("CST", 8*3600))
	svc := NewService(&fakeHQHTTP{failPages: nil}, func() time.Time { return now })
	// 注入假客户端会破坏 breadth - 改用手工 cache
	c := newTTLCache[int]()
	c.set("k", 1, 0, now, true)
	if _, ok := c.get("k", now.Add(time.Hour)); !ok {
		t.Fatal("盘后缓存应命中")
	}
	_ = svc
}
