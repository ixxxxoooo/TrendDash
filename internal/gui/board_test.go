package gui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

type boardFakeHTTP struct {
	failBreadth bool
}

func (f *boardFakeHTTP) Get(ctx context.Context, url string, _ map[string]string) ([]byte, error) {
	if f.failBreadth && strings.Contains(url, "Market_Center.getHQNodeData") {
		return nil, errOffline
	}
	read := func(name string) ([]byte, error) {
		return os.ReadFile(filepath.Join("..", "market", "testdata", name))
	}
	switch {
	case strings.Contains(url, "Market_Center.getHQNodeData"):
		if strings.Contains(url, "page=2") || strings.Contains(url, "page=3") {
			return []byte("[]"), nil
		}
		return read("hq_hs_a_page1.json")
	case strings.Contains(url, "MoneyFlow.ssl_bkzj_bk"):
		if strings.Contains(url, "fenlei=1") {
			return read("sector_con.json")
		}
		return read("sector_ind.json")
	case strings.Contains(url, "MoneyFlow.ssl_bkzj_ssggzj"):
		return read("stock_rank_in.json")
	}
	return nil, errOffline
}

func newBoardTester(t *testing.T, h data.HTTPClient) (*Model, *ui.Tester) {
	t.Helper()
	m := newTestModelHTTP(t, h)
	m.View.Set(ViewBoard)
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

func TestBoardRendersModules(t *testing.T) {
	_, tt := newBoardTester(t, &boardFakeHTTP{})
	for _, want := range []string{"市场看板", "A 股主要指数", "市场情绪", "资金流向", "板块资金榜", "个股主力资金榜", "海外与港股", "大宗商品"} {
		if !tt.HasText(want) {
			t.Errorf("看板缺少 %q,实际部分文本: %q", want, tt.Texts()[:min(30, len(tt.Texts()))])
		}
	}
	saveShot(t, tt, "board-full")
	checkClean(t, tt)
}

func TestBoardModToggleHidesSentiment(t *testing.T) {
	m, tt := newBoardTester(t, &boardFakeHTTP{})
	setPrefs(m, func(p *core.PrefsData) {
		p.BoardMods = []string{"aidx"}
	})
	settle(tt)
	if tt.HasText("市场情绪") {
		t.Fatal("关闭 sentiment 后不应显示市场情绪")
	}
	if !tt.HasText("A 股主要指数") {
		t.Fatal("应仍显示 A 股指数模块")
	}
}

func TestBoardIndexOpensDetail(t *testing.T) {
	m, tt := newBoardTester(t, &boardFakeHTTP{})
	m.View.Set(ViewBoard)
	settle(tt)
	if err := tt.Click("上证指数"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if m.View.Get() != ViewList {
		t.Fatalf("应切到详情视图,实际 %q", m.View.Get())
	}
	if m.Sel.Get() != "sh000001" {
		t.Fatalf("应选中上证指数,实际 %q", m.Sel.Get())
	}
	if !m.selectionValid("sh000001") {
		t.Fatal("指数应在最近查看中可打开详情")
	}
}

func TestBoardBreadthFailureRetry(t *testing.T) {
	m, tt := newBoardTester(t, &boardFakeHTTP{failBreadth: true})
	setPrefs(m, func(p *core.PrefsData) {
		p.BoardMods = []string{"sentiment"}
	})
	settle(tt)
	if !tt.HasText("加载失败") {
		t.Fatalf("广度失败应提示,文本: %q", tt.Texts())
	}
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
}
