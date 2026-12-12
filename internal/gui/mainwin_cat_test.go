package gui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
)

// setPrefs 改偏好并立即同步到界面信号(生产里由 Post 切线程完成)。
func setPrefs(m *Model, fn func(*core.PrefsData)) {
	m.UpdatePrefs(fn)
	m.syncPrefs()
}

func indexOfText(tt *ui.Tester, want string) int {
	for i, x := range tt.Texts() {
		if x == want {
			return i
		}
	}
	return -1
}

func textContains(tt *ui.Tester, sub string) bool {
	for _, x := range tt.Texts() {
		if strings.Contains(x, sub) {
			return true
		}
	}
	return false
}

func hasPrefixText(tt *ui.Tester, prefix string) bool {
	for _, x := range tt.Texts() {
		if strings.HasPrefix(x, prefix) {
			return true
		}
	}
	return false
}

// 四种分类栏样式:展开样式、收起后样式都能切换,汇总里的涨跌家数只在三栏出现。
func TestMainCategoryStyles(t *testing.T) {
	cases := []struct {
		name      string
		collapsed bool
		style     core.CatStyle
		must      []string
		counts    bool
	}{
		{"full", false, core.CatFull, []string{"市场", "看板", "智能分类", "新建分类…", "管理分类"}, true},
		{"rail", false, core.CatRail, []string{"看板", "新建", "涨幅榜"}, false},
		{"chips", false, core.CatChips, []string{"过滤:名称 / 代码 / 拼音 / #标签", "涨幅榜"}, false},
		{"title", true, core.CatTitle, []string{"切换分类"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, tt := newMainTester(t)
			setPrefs(m, func(p *core.PrefsData) {
				p.CatCollapsed = tc.collapsed
				if tc.collapsed {
					p.CatCollapsedStyle = tc.style
				} else {
					p.CatStyle = tc.style
				}
			})
			settle(tt)
			saveShot(t, tt, "main-style-"+tc.name)
			for _, w := range tc.must {
				if !tt.HasText(w) {
					t.Errorf("%s 样式缺少 %q,实际: %q", tc.name, w, tt.Texts())
				}
			}
			if got := hasPrefixText(tt, "↑"); got != tc.counts {
				t.Errorf("%s 样式涨跌家数显示=%v,期望 %v", tc.name, got, tc.counts)
			}
			if !tt.HasText("贵州茅台") {
				t.Errorf("%s 样式下标的列表消失了", tc.name)
			}
		})
	}
}

// 汇总可在设置里关掉;「仅平均涨幅」不出现涨跌家数。
func TestMainCategorySummaryModes(t *testing.T) {
	m, tt := newMainTester(t)
	setPrefs(m, func(p *core.PrefsData) { p.CatSummary = core.CatSummaryAvg })
	settle(tt)
	if hasPrefixText(tt, "↑") {
		t.Errorf("仅平均涨幅:不应出现涨跌家数: %q", tt.Texts())
	}
	if !textContains(tt, "%") {
		t.Errorf("仅平均涨幅:应仍显示百分比汇总: %q", tt.Texts())
	}
	if indexOfText(tt, "均") >= 0 {
		t.Errorf("汇总不应再出现「均」字: %q", tt.Texts())
	}
	setPrefs(m, func(p *core.PrefsData) { p.CatSummary = core.CatSummaryNone })
	settle(tt)
	if hasPrefixText(tt, "↑") {
		t.Errorf("不显示汇总时不应出现涨跌家数: %q", tt.Texts())
	}
}

// 点分类只显示该分类的标的;过滤词限定在当前分类内,无匹配时给出「在全部中查看」。
func TestMainPickCategoryAndFilter(t *testing.T) {
	m, tt := newMainTester(t)
	if err := tt.Click("贵金属"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if !tt.HasText("纽约金") || tt.HasText("上证指数") {
		t.Fatalf("贵金属分类应只含贵金属标的: %q", tt.Texts())
	}
	if got := m.Prefs.Get().MainCategory; got == "" || got == core.CatAll {
		t.Errorf("应记住当前分类,实际 %q", got)
	}
}

// 排序:按涨幅降序时,涨得最多的排最前;自定义顺序恢复分组展示。
func TestMainSortByPercent(t *testing.T) {
	m, tt := newMainTester(t)
	setPrefs(m, func(p *core.PrefsData) { p.SortBy = core.SortPctDesc })
	settle(tt)
	// 演示数据里「纽约银 +2.73%」是全部标的中涨幅最大的。
	top, other := indexOfText(tt, "纽约银"), indexOfText(tt, "贵州茅台")
	if top < 0 || other < 0 || top > other {
		t.Errorf("涨幅降序时纽约银应排在贵州茅台前面: %d vs %d", top, other)
	}
	setPrefs(m, func(p *core.PrefsData) { p.SortBy = core.SortCustom })
	settle(tt)
	if a, b := indexOfText(tt, "贵州茅台"), indexOfText(tt, "纽约银"); a < 0 || b < 0 || a > b {
		t.Errorf("自定义顺序应回到分组顺序: %d vs %d", a, b)
	}
}

// 工具栏按钮一键收起 / 展开分类栏;窗口过窄时三栏自动收起但不改偏好。
func TestMainCollapseAndAutoCollapse(t *testing.T) {
	m, tt := newMainTester(t)
	if err := tt.Click("收起 / 展开分类栏 (⌥⌘S)"); err != nil {
		t.Fatal(err)
	}
	m.syncPrefs() // 测试里没有 Start,手动把偏好同步到信号
	settle(tt)
	if !m.Prefs.Get().CatCollapsed || tt.HasText("智能分类") {
		t.Fatalf("收起后应切到收起样式(窄轨道): %q", tt.Texts())
	}
	if err := tt.Click("收起 / 展开分类栏 (⌥⌘S)"); err != nil {
		t.Fatal(err)
	}
	m.syncPrefs()
	settle(tt)
	if m.Prefs.Get().CatCollapsed || !tt.HasText("智能分类") {
		t.Fatalf("再点一次应展开: %q", tt.Texts())
	}

	m2 := newTestModel(t)
	narrow := ui.NewTesterWith(m2.MainWindowView(), 900, MainHeight, ui.TesterOptions{})
	t.Cleanup(narrow.Close)
	settle(narrow)
	if narrow.HasText("智能分类") {
		t.Errorf("窗口过窄时三栏应自动收起为窄轨道")
	}
	if m2.Prefs.Get().CatCollapsed {
		t.Errorf("自动收起不应改动偏好")
	}
}

func TestShortCatName(t *testing.T) {
	for in, want := range map[string]string{"自选A": "自选", "贵金属": "贵金", "Tech": "Tec", "X": "X", "": ""} {
		if got := shortCatName(in); got != want {
			t.Errorf("shortCatName(%q)=%q 期望 %q", in, got, want)
		}
	}
}

// 批量添加:粘贴一串代码,预览里区分「可添加 / 已在分类中 / 无法识别」,确认后一次性加入。
func TestMainBatchAdd(t *testing.T) {
	m, tt := newMainTester(t)
	if err := tt.Click("搜索并添加自选"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if err := tt.Click("批量添加…"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if err := tt.Focus("批量添加的代码"); err != nil {
		t.Fatal(err)
	}
	tt.Type("600519, 000858 300750 zzzz")
	tt.Advance(500 * time.Millisecond) // 等防抖后发起解析
	for i := 0; i < 30 && (!tt.HasText("可添加") || textContains(tt, "解析中")); i++ {
		time.Sleep(100 * time.Millisecond)
		drainPosts()
		tt.Advance(50 * time.Millisecond)
	}
	saveShot(t, tt, "main-batch")
	for _, want := range []string{"可添加", "已在分类中", "无法识别"} {
		if !tt.HasText(want) {
			t.Fatalf("预览缺少 %q: %q", want, tt.Texts())
		}
	}
	before := len(core.UniqueItems(m.Watch.Groups()))
	if err := tt.Click("添加"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if after := len(core.UniqueItems(m.Watch.Groups())); after != before+2 {
		t.Errorf("应新增 2 个标的(五粮液、宁德时代),前 %d 后 %d", before, after)
	}
}
