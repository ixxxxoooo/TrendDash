package gui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
)

// newFloatTester 构造指定形态的悬浮窗测试器,并记录控制器收到的窗口尺寸。
func newFloatTester(t *testing.T, style core.FloatingStyle, w, h int) (*Model, *ui.Tester, *[2]float32) {
	t.Helper()
	m := newTestModel(t)
	m.UpdatePrefs(func(p *core.PrefsData) { p.FloatingStyle = style; p.FloatingVisible = true })
	m.syncPrefs()
	var got [2]float32
	m.Hooks.ResizeFloating = func(w, h float32) { got = [2]float32{w, h} }
	tt := ui.NewTesterWith(m.FloatingView(), float32(w), float32(h), ui.TesterOptions{})
	t.Cleanup(tt.Close)
	settle(tt)
	return m, tt, &got
}

func TestFloatingCapsule(t *testing.T) {
	m, tt, got := newFloatTester(t, core.StyleCapsule, 232, 34)
	saveShot(t, tt, "float-capsule")
	if *got != [2]float32{232, 34} {
		t.Errorf("胶囊窗口尺寸应为 232x34,实际 %v", *got)
	}
	if !tt.HasText("贵州茅台") {
		t.Fatalf("胶囊应先显示第一只,实际 %q", tt.Texts())
	}
	if err := tt.Click("贵州茅台"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if !tt.HasText("上证指数") || len(m.FloatingSymbols()) < 2 {
		t.Errorf("点击后应轮换到下一只,实际 %q", tt.Texts())
	}
	saveShot(t, tt, "float-capsule-2")
}

func TestFloatingList(t *testing.T) {
	m, tt, got := newFloatTester(t, core.StyleList, 280, 192)
	n := min(len(m.FloatingSymbols()), 8)
	if want := float32(n*30 + 12); got[1] != want {
		t.Errorf("列表高度应为 %v,实际 %v", want, got[1])
	}
	tt.SetDark(true)
	settle(tt)
	saveShot(t, tt, "float-list-dark")
	tt.SetDark(false)
	settle(tt)
	saveShot(t, tt, "float-list")
	// 悬停不再展开:鼠标放上去,窗口高度保持不变。
	if err := tt.Hover("沪深300"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if want := float32(n*30 + 12); got[1] != want {
		t.Errorf("悬停不应展开,高度应保持 %v,实际 %v", want, got[1])
	}
	// 点击才展开,再点收起。
	if err := tt.Click("沪深300"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if want := float32(n*30 + 12 + 96); got[1] != want {
		t.Errorf("点击后高度应为 %v,实际 %v", want, got[1])
	}
	saveShot(t, tt, "float-list-expanded")
	if err := tt.Click("沪深300"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(floatResizeShrinkDelay + 400*time.Millisecond)
	settle(tt)
	if want := float32(n*30 + 12); got[1] != want {
		t.Errorf("再次点击后应收起,高度应为 %v,实际 %v", want, got[1])
	}
}

// 双击某行:打开主窗口并定位到该标的,且不改变展开状态。
func TestFloatingListDoubleClick(t *testing.T) {
	m, tt, got := newFloatTester(t, core.StyleList, 280, 192)
	var opened string
	m.Hooks.OpenMain = func(full string) { opened = full }
	r, ok := tt.Find("沪深300")
	if !ok {
		t.Fatalf("找不到「沪深300」,实际 %q", tt.Texts())
	}
	before := got[1]
	tt.ClickAt(r.Center()) // 第一下:展开
	tt.ClickCount(r.Center(), 2)
	settle(tt)
	if opened != "sh000300" {
		t.Errorf("双击应打开 sh000300,实际 %q", opened)
	}
	if got[1] != before {
		t.Errorf("双击不应改变展开状态,高度应保持 %v,实际 %v", before, got[1])
	}
}

func TestFloatingCard(t *testing.T) {
	_, tt, got := newFloatTester(t, core.StyleCard, 206, 132)
	saveShot(t, tt, "float-card")
	if *got != [2]float32{206, 132} {
		t.Errorf("卡片窗口尺寸应为 206x132,实际 %v", *got)
	}
}

func TestFloatingCategory(t *testing.T) {
	m, tt, got := newFloatTester(t, core.StyleList, 280, 192)
	tt.Hover("沪深300")
	settle(tt)
	if err := tt.Click("切换分类"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	saveShot(t, tt, "float-category")
	if got[0] != 280+124+8 {
		t.Errorf("分类面板展开后宽度应为 412,实际 %v", got[0])
	}
	if err := tt.Click("全部"); err != nil {
		t.Fatal(err)
	}
	if m.Prefs.Get().FloatingGroupID != FloatingCategoryAll {
		t.Error("点击「全部」后应切到全部分类")
	}
}

// 分类面板有多少分类就列多少,窗口高度随之增长,不再封顶出现滚动条。
func TestFloatWindowSizeShowsAllCategories(t *testing.T) {
	for _, rows := range []int{3, 8, 9, 14} {
		_, h := FloatWindowSize(280, 50, rows)
		if want := float32(rows)*floatCatRowH + 12; h != want {
			t.Errorf("%d 个分类时窗口高度应为 %v,实际 %v", rows, want, h)
		}
	}
	if w, h := FloatWindowSize(280, 192, 0); w != 280 || h != 192 {
		t.Errorf("面板收起时应为卡片尺寸,实际 %v x %v", w, h)
	}
}

// 按住拖动:移动超过阈值就移动窗口且不触发点击;不动则松手算一次点击。
func TestFloatingDragMovesWindow(t *testing.T) {
	m, tt, _ := newFloatTester(t, core.StyleCapsule, 232, 34)
	var begins, moves int
	m.Hooks.FloatDragBegin = func() { begins++ }
	m.Hooks.FloatDragMove = func() { moves++ }
	r, ok := tt.Find("贵州茅台")
	if !ok {
		t.Fatal("找不到胶囊内容")
	}
	p := r.Center()
	tt.PressButton(p, 0, 1)
	for i := 1; i <= 5; i++ {
		tt.MoveTo(ui.Point{X: p.X + float32(i)*8, Y: p.Y})
	}
	tt.ReleaseButton(ui.Point{X: p.X + 40, Y: p.Y}, 0)
	settle(tt)
	if begins != 1 || moves == 0 {
		t.Errorf("拖动应回调 Begin 一次、Move 多次,实际 %d / %d", begins, moves)
	}
	if !tt.HasText("贵州茅台") {
		t.Errorf("拖动不应触发点击轮换,实际 %q", tt.Texts())
	}
	// 没有移动的点击仍然轮换。
	moves = 0
	tt.ClickAt(ui.Point{X: p.X, Y: p.Y})
	settle(tt)
	if moves != 0 {
		t.Error("单击不应移动窗口")
	}
	if tt.HasText("贵州茅台") {
		t.Errorf("单击应轮换到下一只,实际 %q", tt.Texts())
	}
}
