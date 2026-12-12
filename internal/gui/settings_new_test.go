package gui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
)

func TestSettingsNewSections(t *testing.T) {
	m, tt := newMainTester(t)
	m.Settings.Set(true)
	settle(tt)
	for _, want := range []string{
		"偏好设置", "分类栏样式", "打开时先显示", "看板", "历史数据", "自动补全历史",
		"快讯", "快讯提醒", "技术标签", "显示竞价区", "价格提醒",
	} {
		if !tt.HasText(want) {
			t.Errorf("设置页缺少 %q", want)
		}
	}
	if err := tt.Click("看板"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if !tt.HasText("A 股指数") {
		t.Error("应跳到看板分区")
	}
	m.SettingsJump.Set("hist")
	settle(tt)
	m.UpdatePrefs(func(p *core.PrefsData) { p.HistAuto = false })
	if err := tt.Click("自动补全历史"); err != nil {
		t.Fatal(err)
	}
	if m.Prefs.Get().HistAuto {
		t.Error("HistAuto 应已关闭")
	}
	m.SettingsJump.Set("main")
	settle(tt)
	if err := tt.Click("仅标题"); err != nil {
		t.Fatal(err)
	}
	if m.Prefs.Get().CatCollapsedStyle != core.CatTitle {
		t.Error("收起后样式应为 title")
	}
	var sent []Notice
	m.Hooks.Notify = func(n Notice) error { sent = append(sent, n); return nil }
	m.SettingsJump.Set("alert")
	settle(tt)
	if err := tt.Click("发送测试通知"); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 {
		t.Errorf("点击测试通知应发出 1 条,实际 %d", len(sent))
	}
}

func TestSettingsSearchFilter(t *testing.T) {
	m, tt := newMainTester(t)
	m.Settings.Set(true)
	settle(tt)
	if !tt.HasText("红涨绿跌(A 股习惯)") {
		t.Fatal("缺外观行")
	}
	if err := tt.Click("搜索设置"); err == nil {
		tt.Compose("竞价", 0)
		settle(tt)
	}
	if !tt.HasText("显示竞价区") {
		t.Error("搜索「竞价」应保留交易日历相关行")
	}
}

func TestSettingsNavScrollSpy(t *testing.T) {
	m, tt := newMainTester(t)
	m.Settings.Set(true)
	settle(tt)
	if err := tt.Click("关于"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if !tt.HasText("MIT License") {
		t.Fatal("应滚到关于分区")
	}
	if r, ok := tt.Find("关于"); ok {
		tt.Wheel(ui.Point{X: r.X + 4, Y: r.Y + 4}, 0, -4000, true, 0)
		settle(tt)
	}
}
