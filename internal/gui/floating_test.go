package gui

import (
	"testing"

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
	// 悬停展开。
	if err := tt.Hover("沪深300"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if want := float32(n*30 + 12 + 96); got[1] != want {
		t.Errorf("展开后高度应为 %v,实际 %v", want, got[1])
	}
	saveShot(t, tt, "float-list-expanded")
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
