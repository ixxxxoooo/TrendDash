package gui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

type limitFakeHTTP struct {
	fail bool
}

func hqListPage(url string) int {
	i := strings.Index(url, "page=")
	if i < 0 {
		return 0
	}
	n := 0
	for _, c := range url[i+5:] {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func (f *limitFakeHTTP) Get(ctx context.Context, url string, headers map[string]string) ([]byte, error) {
	if f.fail && strings.Contains(url, "Market_Center.getHQNodeData") {
		return nil, errOffline
	}
	if strings.Contains(url, "Market_Center.getHQNodeData") {
		if p := hqListPage(url); p != 1 {
			return []byte("[]"), nil
		}
		body := `[{"symbol":"sh600519","code":"600519","name":"涨停测","trade":"110.00","settlement":"100.00","high":"110.00","low":"105.00","changepercent":10.0,"volume":1000,"amount":200000000,"turnoverratio":5.5},{"symbol":"sz000001","code":"000001","name":"炸板测","trade":"10.80","settlement":"10.00","high":"11.00","low":"10.50","changepercent":8.0,"volume":2000,"amount":150000000,"turnoverratio":3.2},{"symbol":"sz000002","code":"000002","name":"跌停测","trade":"9.00","settlement":"10.00","high":"9.10","low":"9.00","changepercent":-10.0,"volume":800,"amount":80000000,"turnoverratio":1.1}]`
		return []byte(body), nil
	}
	return nil, errOffline
}

func newLimitTester(t *testing.T, h data.HTTPClient) (*Model, *ui.Tester) {
	t.Helper()
	m := newTestModelHTTP(t, h)
	m.Start()
	t.Cleanup(m.Stop)
	m.View.Set(ViewLimit)
	tt := ui.NewTesterWith(m.MainWindowView(), MainWidth, MainHeight, ui.TesterOptions{})
	t.Cleanup(tt.Close)
	settle(tt)
	drainPosts()
	time.Sleep(400 * time.Millisecond)
	drainPosts()
	tt.Advance(500 * time.Millisecond)
	drainPosts()
	return m, tt
}

func TestLimitViewRendersPools(t *testing.T) {
	_, tt := newLimitTester(t, &limitFakeHTTP{})
	for _, want := range []string{"涨跌停", "涨停板", "跌停板", "炸板", "涨停测", "封板率"} {
		if !tt.HasText(want) {
			t.Fatalf("缺少 %q,部分文本 %v", want, tt.Texts()[:min(25, len(tt.Texts()))])
		}
	}
	if r1, ok := tt.Find("现价"); ok {
		if r2, ok2 := tt.Find("涨跌幅"); ok2 && r1.X != r2.X {
			// 表头列位置应稳定(现价在涨跌幅左侧)
			if r1.X >= r2.X {
				t.Fatalf("表头列顺序异常:现价 %v 涨跌幅 %v", r1, r2)
			}
		}
	}
	saveShot(t, tt, "limit-view")
	checkClean(t, tt)
}

func TestLimitViewFailRetry(t *testing.T) {
	_, tt := newLimitTester(t, &limitFakeHTTP{fail: true})
	if !tt.HasText("加载失败") {
		t.Fatal("应显示加载失败")
	}
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	checkClean(t, tt)
}

func TestLimitRowOpensDetail(t *testing.T) {
	m, tt := newLimitTester(t, &limitFakeHTTP{})
	if err := tt.Click("涨停测"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if m.View.Get() != ViewList {
		t.Fatalf("应进入详情,实际 %q", m.View.Get())
	}
	if m.Sel.Get() != "sh600519" {
		t.Fatalf("应选中 sh600519,实际 %q", m.Sel.Get())
	}
	checkClean(t, tt)
}

func TestLimitBlastTab(t *testing.T) {
	_, tt := newLimitTester(t, &limitFakeHTTP{})
	if err := tt.Click("炸板 1"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	drainPosts()
	if !tt.HasText("最高涨幅") || !tt.HasText("炸板测") {
		t.Fatalf("炸板页应显示最高涨幅与炸板测,文本: %v", tt.Texts()[:min(30, len(tt.Texts()))])
	}
	checkClean(t, tt)
}
