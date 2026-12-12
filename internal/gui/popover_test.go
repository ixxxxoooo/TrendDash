package gui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPopoverRenders(t *testing.T) {
	m := newTestModel(t)
	tt := ui.NewTesterWith(m.PopoverView(), PopoverWidth, 480, ui.TesterOptions{})
	t.Cleanup(tt.Close)
	tt.Advance(100 * time.Millisecond)
	saveShot(t, tt, "popover-light")
	for _, want := range []string{"贵州茅台", "上证指数", "自选A", "退出程序"} {
		if !tt.HasText(want) {
			t.Errorf("Popover 缺少文本 %q,实际: %q", want, tt.Texts())
		}
	}
	checkClean(t, tt)
}

// 悬停不展开,点击才展开,再点收起。
func TestPopoverRowClickToExpand(t *testing.T) {
	m := newTestModel(t)
	tt := ui.NewTesterWith(m.PopoverView(), PopoverWidth, 560, ui.TesterOptions{})
	t.Cleanup(tt.Close)
	tt.Advance(100 * time.Millisecond)
	if err := tt.Hover("贵州茅台"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second) // 远超旧版的 350ms 停留
	if tt.HasText("今开") {
		t.Fatal("悬停不应展开分时区")
	}
	if err := tt.Click("贵州茅台"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(600 * time.Millisecond)
	if !tt.HasText("今开") {
		t.Fatalf("点击后应展开分时区,实际 %q", tt.Texts())
	}
	if err := tt.Click("贵州茅台"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(600 * time.Millisecond)
	if tt.HasText("今开") {
		t.Fatal("再次点击应收起")
	}
}

// 记住 Popover 上次停留的分组。
func TestPopoverRemembersGroup(t *testing.T) {
	m := newTestModel(t)
	tt := ui.NewTesterWith(m.PopoverView(), PopoverWidth, 480, ui.TesterOptions{})
	t.Cleanup(tt.Close)
	tt.Advance(100 * time.Millisecond)
	gs := m.GroupsSig.Get()
	if len(gs) < 2 {
		t.Skip("测试数据不足两个分组")
	}
	if err := tt.Click(gs[1].Name); err != nil {
		t.Fatal(err)
	}
	if got := m.Prefs.Get().PopoverGroupID; got != gs[1].ID {
		t.Errorf("应记住分组 %q,实际 %q", gs[1].ID, got)
	}
}

// 列表区高度只取决于「最大分组」,与当前分组、展开状态无关,切换分类不会让窗口变高变矮。
func TestPopoverListHeight(t *testing.T) {
	cases := []struct {
		items   int
		minimal bool
		want    float32
	}{
		{0, false, popoverListMinH},
		{3, false, popoverListMinH},
		{6, false, 6*46 + popoverExpandRoom + 4},
		{12, false, popoverListMaxH},
		{8, true, 8*30 + popoverExpandRoom + 4},
		{40, true, popoverListMaxH},
	}
	for _, c := range cases {
		if got := PopoverListHeight(c.items, c.minimal); got != c.want {
			t.Errorf("PopoverListHeight(%d, %v) = %v,应为 %v", c.items, c.minimal, got, c.want)
		}
	}
}
