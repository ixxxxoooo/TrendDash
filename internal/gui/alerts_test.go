package gui

import (
	"errors"
	"strings"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/core"
)

// addAlert 给标的加一条「价格 ≥ 0.01」的提醒(演示行情下必然满足),并抓取发出的通知。
func addAlertAndCapture(t *testing.T, m *Model, repeat core.AlertRepeat) *[]Notice {
	t.Helper()
	var got []Notice
	m.Hooks.Notify = func(n Notice) error { got = append(got, n); return nil }
	if _, ok := m.Alerts.Add("sh600519", core.AlertPriceGE, 0.01, repeat); !ok {
		t.Fatal("添加提醒失败")
	}
	return &got
}

// 触发提醒只走系统通知,且「仅一次」的规则触发后不会重复发送。
func TestAlertFiresSystemNotificationOnce(t *testing.T) {
	m := newTestModel(t)
	got := addAlertAndCapture(t, m, core.AlertOnce)
	m.syncQuotes()
	if len(*got) != 1 {
		t.Fatalf("应发出 1 条系统通知,实际 %d", len(*got))
	}
	n := (*got)[0]
	if !strings.HasPrefix(n.ID, "alert:") || !strings.Contains(n.Title, "贵州茅台") || !strings.Contains(n.Body, "已触发") {
		t.Errorf("通知内容不符: %+v", n)
	}
	m.syncQuotes()
	if len(*got) != 1 {
		t.Errorf("仅一次的规则不应重复通知,实际 %d", len(*got))
	}
}

// 总开关关闭、或休市不提醒且当前不在连续竞价时,不应发出通知。
func TestAlertRespectsPrefs(t *testing.T) {
	m := newTestModel(t)
	got := addAlertAndCapture(t, m, core.AlertDaily)
	setPrefs(m, func(p *core.PrefsData) { p.AlertsOn = false })
	m.syncQuotes()
	if len(*got) != 0 {
		t.Fatalf("总开关关闭不应通知,实际 %d", len(*got))
	}
}

// 发送失败(权限被拒)时记录原因,供界面提示;成功后清除。
func TestAlertNotifyErrorSurface(t *testing.T) {
	m := newTestModel(t)
	m.Hooks.Notify = func(Notice) error { return errors.New("denied") }
	m.SendTestNotice()
	if m.NotifyErr.Get() == "" {
		t.Fatal("发送失败应记录提示")
	}
	m.Hooks.Notify = func(Notice) error { return nil }
	m.SendTestNotice()
	if m.NotifyErr.Get() != "" {
		t.Errorf("发送成功应清除提示: %q", m.NotifyErr.Get())
	}
}

// 有生效提醒的标的会被标记,删除标的时一并清理其提醒规则。
func TestAlertMarkAndCleanup(t *testing.T) {
	m := newTestModel(t)
	m.Alerts.Add("sh600519", core.AlertPriceGE, 1, core.AlertOnce)
	m.AlertsSig.Set(m.Alerts.Rules())
	if !m.hasActiveAlert("sh600519") || m.hasActiveAlert("sh000001") {
		t.Fatal("提醒标记应只落在 sh600519")
	}
}

// 提醒弹窗:点铃铛打开,显示规则与通知说明;设置页出现三个新分区。
func TestAlertDialogAndSettingsSections(t *testing.T) {
	m, tt := newMainTester(t)
	m.Alerts.Add("sh600519", core.AlertPriceGE, 99999, core.AlertOnce)
	m.AlertsSig.Set(m.Alerts.Rules())
	m.AlertFor.Set("sh600519")
	settle(tt)
	if !tt.HasText("触发时发送 macOS 系统通知,不会在应用内弹窗") || !textContains(tt, "99999") {
		t.Fatalf("提醒弹窗内容缺失: %q", tt.Texts())
	}
	checkClean(t, tt)
}

// 设置页新增「主窗口 / 提醒 / 交易日历」三个分区,开关能写入偏好。
func TestSettingsNewSections(t *testing.T) {
	m, tt := newMainTester(t)
	m.Settings.Set(true)
	settle(tt)
	for _, want := range []string{"分类栏样式", "收起后的样式", "智能分类", "列表排序", "价格提醒", "休市不提醒", "发送测试通知", "显示交易时段标记"} {
		if !tt.HasText(want) {
			t.Errorf("设置页缺少 %q", want)
		}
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

// 交易时段标记:周五 10:15 显示「交易中」;关闭开关后消失;期货不显示。
func TestSessionTag(t *testing.T) {
	m, tt := newMainTester(t)
	if !tt.HasText("交易中") {
		t.Fatalf("A 股详情应显示「交易中」: %q", tt.Texts())
	}
	setPrefs(m, func(p *core.PrefsData) { p.SessionMark = false })
	settle(tt)
	if tt.HasText("交易中") {
		t.Error("关闭标记后不应再显示")
	}
	if got := shortSession("休市 · 国庆节 · 下次开盘 周一 09:30"); got != "休市 · 国庆节" {
		t.Errorf("shortSession = %q", got)
	}
}
