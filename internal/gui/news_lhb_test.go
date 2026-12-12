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
	"github.com/ixxxxoooo/TrendDash/internal/news"
)

type fixtureHTTP struct {
	emptyLHBDay string
}

func (f *fixtureHTTP) Get(_ context.Context, url string, _ map[string]string) ([]byte, error) {
	switch {
	case strings.Contains(url, "zhibo.sina.com.cn"):
		return os.ReadFile(filepath.Join("..", "news", "testdata", "sina_feed.json"))
	case strings.Contains(url, "10jqka.com.cn/tapp/news"):
		return os.ReadFile(filepath.Join("..", "news", "testdata", "jqka_push.json"))
	case strings.Contains(url, "wscn.awtmt.com"):
		return os.ReadFile(filepath.Join("..", "news", "testdata", "wscn_lives.json"))
	case strings.Contains(url, "cls.cn/v1/roll"):
		return os.ReadFile(filepath.Join("..", "news", "testdata", "cls_roll.json"))
	case strings.Contains(url, "vInvestConsult/kind/lhb"):
		if f.emptyLHBDay != "" && strings.Contains(url, "tradedate="+f.emptyLHBDay) {
			return []byte("<html><body>empty</body></html>"), nil
		}
		return os.ReadFile(filepath.Join("..", "lhb", "testdata", "sina_day_fragment.html"))
	case strings.Contains(url, "getLHBComBSData"):
		return os.ReadFile(filepath.Join("..", "lhb", "testdata", "sina_seats.jsonp"))
	case strings.Contains(url, "lhbggxq/report"):
		return os.ReadFile(filepath.Join("..", "lhb", "testdata", "jqka_report_fragment.html"))
	default:
		return nil, errOffline
	}
}

func newNewsLHBTester(t *testing.T) (*Model, *ui.Tester, *fixtureHTTP) {
	t.Helper()
	h := &fixtureHTTP{}
	m, err := NewModel(Env{Router: data.NewDemoRouter(), Post: testPost, Version: "1.0.0", Now: func() time.Time {
		return time.Date(2025, 12, 12, 20, 0, 0, 0, time.FixedZone("CST", 8*3600))
	}, HTTP: h})
	if err != nil {
		t.Fatal(err)
	}
	m.Store.Refresh(t.Context(), 0)
	m.syncQuotes()
	m.syncGroups()
	m.syncPrefs()
	m.Start()
	t.Cleanup(m.Stop)
	tt := ui.NewTesterWith(m.MainWindowView(), MainWidth, MainHeight, ui.TesterOptions{})
	t.Cleanup(tt.Close)
	return m, tt, h
}

func TestNewsViewRendersAndMarkRead(t *testing.T) {
	m, tt, h := newNewsLHBTester(t)
	ctx := context.Background()
	if err := m.pollNewsOnce(ctx); err != nil {
		t.Fatal(err)
	}
	drainPosts()
	if n := m.svc.News.Unread(); n == 0 {
		t.Fatalf("首轮入库后应有未读,实际 %d", n)
	}
	if err := m.pollNewsOnce(ctx); err != nil {
		t.Fatal(err)
	}
	drainPosts()
	m.View.Set(ViewNews)
	settle(tt)
	if m.svc.News.Unread() != 0 {
		t.Fatalf("进入快讯页后未读应为 0,实际 %d", m.svc.News.Unread())
	}
	if !tt.HasText("快讯") || !tt.HasText("商务部") {
		t.Fatalf("快讯列表缺失,文本: %q", tt.Texts())
	}
	saveShot(t, tt, "news-view")
	checkClean(t, tt)
	_ = h
}

func TestNewsFilterImportant(t *testing.T) {
	m, tt, _ := newNewsLHBTester(t)
	ctx := context.Background()
	_ = m.pollNewsOnce(ctx)
	drainPosts()
	m.View.Set(ViewNews)
	settle(tt)
	if err := tt.Click("重要"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if strings.Contains(strings.Join(tt.Texts(), "|"), "天津推进新型体校") {
		t.Fatal("普通条目不应出现在「重要」筛选")
	}
	checkClean(t, tt)
}

func TestNewsPickSymbol(t *testing.T) {
	m, tt, _ := newNewsLHBTester(t)
	m.svc.News.Merge([]news.Item{{
		ID: "t:1", Sources: []news.SourceID{news.SourceSina}, Time: m.now(),
		Title: "公司快讯", Content: "测试关联标的", Stocks: []string{"sh600519"},
	}})
	drainPosts()
	m.bumpNews()
	m.View.Set(ViewNews)
	settle(tt)
	// 市场视图没有左侧标的列表了,关联标的 chip 在快讯列表底部:先滚到那里。
	tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 3000)
	settle(tt)
	if err := tt.Click("贵州茅台"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if m.View.Get() != ViewList || m.Sel.Get() != "sh600519" {
		t.Fatalf("应跳转到详情 view=%q sel=%q", m.View.Get(), m.Sel.Get())
	}
}

func TestNewsNotifications(t *testing.T) {
	m, _, _ := newNewsLHBTester(t)
	var got []Notice
	m.Hooks.Notify = func(n Notice) error { got = append(got, n); return nil }
	ctx := context.Background()
	_ = m.pollNewsOnce(ctx)
	drainPosts()
	added := []news.Item{{
		ID: "n:imp", Sources: []news.SourceID{news.SourceSina}, Time: m.now(),
		Level: news.LevelCritical, Title: "重要测试", Content: "回购进展",
	}}
	m.svc.Poller.Seeded = true
	plan := m.newsNotifyPlan(added)
	if len(plan) == 0 {
		t.Fatal("应规划出通知")
	}
	m.deliverNewsNotifications(m.filterNewsNotify(added, m.now()))
	if len(got) == 0 {
		t.Fatal("应发出系统通知")
	}
	if !strings.Contains(got[0].ID, "news:") {
		t.Fatalf("通知 ID 应为 news: 前缀,实际 %q", got[0].ID)
	}
}

func TestLHBViewDateAndDetail(t *testing.T) {
	m, tt, _ := newNewsLHBTester(t)
	m.View.Set(ViewLHB)
	settle(tt)
	if !tt.HasText("中兴通讯") {
		t.Fatalf("应有上榜数据,文本: %q", tt.Texts())
	}
	if err := tt.Click("中兴通讯"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if !tt.HasText("买入前五席位") {
		t.Fatalf("应展开席位,文本: %q", tt.Texts())
	}
	saveShot(t, tt, "lhb-view")
	text := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(text, "机构") && !strings.Contains(text, "证券") {
		t.Fatalf("席位名称缺失: %q", text)
	}
	if err := tt.Click("▶"); err == nil {
		settle(tt)
	}
	checkClean(t, tt)
}

func TestNewsNotifyQuietNight(t *testing.T) {
	m, _, _ := newNewsLHBTester(t)
	m.UpdatePrefs(func(p *core.PrefsData) {
		p.NewsQuiet = true
		p.NewsScope = "important"
		p.NewsKeywords = ""
	})
	night := time.Date(2025, 12, 12, 2, 0, 0, 0, time.FixedZone("CST", 8*3600))
	m.now = func() time.Time { return night }
	normal := news.Item{ID: "a", Sources: []news.SourceID{news.SourceSina}, Time: night, Level: news.LevelNormal, Content: "普通"}
	imp := news.Item{ID: "b", Sources: []news.SourceID{news.SourceSina}, Time: night, Level: news.LevelImportant, Title: "重要"}
	out := m.filterNewsNotify([]news.Item{normal, imp}, night)
	if len(out) != 1 || out[0].ID != "b" {
		t.Fatalf("夜间应只保留重要, %+v", out)
	}
}

// 龙虎榜:表头与每一行的列必须左对齐(之前表头少了 Basis / MinWidth 导致错位),
// 双击一行要跳到该股票的行情详情。
func TestLHBColumnsAlignedAndDoubleClickJump(t *testing.T) {
	m, tt, _ := newNewsLHBTester(t)
	m.View.Set(ViewLHB)
	settle(tt)
	head, ok1 := tt.Find("股票")
	row, ok2 := tt.Find("中兴通讯")
	if !ok1 || !ok2 {
		t.Fatalf("找不到表头或行: %v %v", ok1, ok2)
	}
	// 行是一个带 8pt 内边距的按钮,Find 返回的是按钮外框;列内文字的左缘 = 外框 + 8,与表头(同样 8pt 内边距)对齐。
	if d := head.X - (row.X + 8); d > 1.5 || d < -1.5 {
		t.Errorf("「股票」列表头与行左缘错位 %.1f(表头 %.1f,行 %.1f)", d, head.X, row.X+8)
	}
	hr, ok3 := tt.Find("上榜原因")
	if !ok3 {
		t.Fatal("找不到「上榜原因」")
	}
	if rr, ok := tt.Find("日涨幅偏离值达7%的证券"); ok {
		if d := hr.X - rr.X; d > 1.5 || d < -1.5 {
			t.Errorf("「上榜原因」列错位 %.1f", d)
		}
	}
	tt.ClickCount(row.Center(), 2)
	settle(tt)
	if m.View.Get() != ViewList || m.Sel.Get() == "" {
		t.Fatalf("双击应跳到行情详情 view=%q sel=%q", m.View.Get(), m.Sel.Get())
	}
}
