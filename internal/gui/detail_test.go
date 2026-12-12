package gui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/tags"
)

type marketFixtureHTTP struct {
	t *testing.T
}

func (h marketFixtureHTTP) Get(_ context.Context, url string, _ map[string]string) ([]byte, error) {
	dir := filepath.Join("..", "market", "testdata")
	switch {
	case strings.Contains(url, "ssl_qsfx_zjlrqs"):
		return os.ReadFile(filepath.Join(dir, "zjlrqs_600519.json"))
	case strings.Contains(url, "ssl_qsfx_lscjfb"):
		if strings.Contains(url, "page=2") || strings.Contains(url, "page=3") {
			return []byte("[]"), nil
		}
		return os.ReadFile(filepath.Join(dir, "lscjfb_600519_tail.json"))
	case strings.Contains(url, "getHQNodeData"):
		return os.ReadFile(filepath.Join(dir, "hq_hs_a_page1.json"))
	}
	return nil, errOffline
}

func TestHintForStatKeys(t *testing.T) {
	for _, key := range []string{"今开", "换手率", "振幅", "成交量", "成交额", "MACD"} {
		if _, ok := tags.HintFor(key); !ok {
			t.Fatalf("缺少 Hint %q", key)
		}
	}
	if hintTip("MACD")() == "" {
		t.Fatal("hintTip 应返回 MACD 说明")
	}
}

func TestDetailTagsInlineSameRow(t *testing.T) {
	m, tt := newMainTester(t)
	m.Sel.Set("sh600519")
	settle(tt)
	saveShot(t, tt, "detail-tags")
	codeR, ok := tt.Find("SH 600519")
	if !ok {
		t.Fatalf("应找到代码文本,全文: %q", tt.Texts())
	}
	found := 0
	for _, lbl := range tt.Texts() {
		if lbl != "下降趋势" && lbl != "上升趋势" && !strings.HasPrefix(lbl, "MACD") && lbl != "多头排列" && lbl != "空头排列" {
			continue
		}
		tr, ok := tt.Find(lbl)
		if !ok {
			continue
		}
		found++
		// 标签必须在「名称 + 代码」这一行的后面:同一行(Y 接近)且在代码右侧,而不是另起一行。
		if tr.Y < codeR.Y-8 || tr.Y > codeR.Y+8 || tr.X < codeR.X {
			t.Errorf("标签 %q 应在名称代码行的后面,标签=%v 代码=%v", lbl, tr, codeR)
		}
	}
	if found == 0 {
		t.Errorf("应至少显示一个技术标签,全文: %q", tt.Texts())
	}
	checkClean(t, tt)
}

func TestDetailTagsOff(t *testing.T) {
	m, tt := newMainTester(t)
	setPrefs(m, func(p *core.PrefsData) { p.TagsOn = false })
	m.Sel.Set("sz300750")
	settle(tt)
	for _, x := range tt.Texts() {
		if strings.Contains(x, "MACD") && strings.HasPrefix(x, "MACD") {
			t.Errorf("TagsOn=false 不应显示技术标签,看到 %q", x)
		}
	}
}

func TestDetailStockFlowPanel(t *testing.T) {
	m := newTestModelHTTP(t, marketFixtureHTTP{t: t})
	m.View.Set(ViewList)
	m.Sel.Set("sh600519")
	tt := ui.NewTesterWith(m.MainWindowView(), MainWidth, MainHeight, ui.TesterOptions{})
	t.Cleanup(tt.Close)
	settle(tt)
	hasFlow := false
	for _, x := range tt.Texts() {
		if strings.HasPrefix(x, "+") && strings.HasSuffix(x, "亿") {
			hasFlow = true
		}
	}
	if !hasFlow {
		t.Fatalf("个股应显示资金流向数字,全文: %q", tt.Texts())
	}
	saveShot(t, tt, "detail-flow-600519")
}

func TestDetailIndexNoStockFlow(t *testing.T) {
	m := newTestModelHTTP(t, marketFixtureHTTP{t: t})
	m.View.Set(ViewList)
	m.Sel.Set("sh000001")
	tt := ui.NewTesterWith(m.MainWindowView(), MainWidth, MainHeight, ui.TesterOptions{})
	t.Cleanup(tt.Close)
	settle(tt)
	for _, x := range tt.Texts() {
		if strings.Contains(x, "今日主力净流") {
			t.Fatalf("指数不应显示个股主力行: %q", x)
		}
	}
	joined := strings.Join(tt.Texts(), "|")
	// 没有个股资金流向时不再放一块写着「暂无」的空面板,而是用全球联动填满。
	if strings.Contains(joined, "暂无资金流向") {
		t.Errorf("指数详情不应出现空的资金流向面板: %q", joined)
	}
	if !strings.Contains(joined, "全球联动") {
		t.Errorf("指数详情底部应显示全球联动: %q", joined)
	}
}

// 从看板 / 龙虎榜等地方点进来的、不在自选里的标的,也必须被纳入行情刷新,
// 否则详情只有名称、没有现价和涨跌幅(「只显示了一个,涨跌幅都没有」的根因)。
func TestDetailOffWatchlistSymbolGetsQuoteRequest(t *testing.T) {
	m, tt := newMainTester(t)
	const full = "sz002594" // 不在默认自选里
	for _, sym := range m.allSymbols() {
		if sym.Full() == full {
			t.Skip("测试数据的自选里已有该标的")
		}
	}
	m.pickSymbol(full) // 与真实点击路径一致:同时加入「最近查看」
	settle(tt)
	found := false
	for _, sym := range m.allSymbols() {
		if sym.Full() == full {
			found = true
		}
	}
	if !found {
		t.Fatalf("打开详情的标的应被纳入行情刷新列表 sel=%q syms=%v all=%v", m.Sel.Peek(), m.detailSyms, m.allSymbols())
	}
	// 没有行情时给出提示条,而不是一片「--」。
	if !tt.HasText("正在获取行情…") && !tt.HasText("行情暂未获取到(数据源无响应或不支持该标的),可点右侧重试") {
		t.Errorf("没有行情时应显示提示条,全文: %q", tt.Texts())
	}
	saveShot(t, tt, "detail-quote-fail")
	if _, ok := tt.Find("重试"); ok {
		tt.Click("重试")
		settle(tt)
	}
	// 切走后登记应被注销。
	m.Sel.Set("sh600519")
	settle(tt)
	for _, sym := range m.allSymbols() {
		if sym.Full() == full {
			t.Error("离开详情后不应继续刷新该标的")
		}
	}
	checkClean(t, tt)
}
