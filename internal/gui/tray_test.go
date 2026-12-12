package gui

import (
	"strings"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 菜单栏内容:文字模式不带图标、指定标的、显示信息、名称标识、箭头、轮播、仅图标、无标的回落。
func TestTrayInfo(t *testing.T) {
	m := newTestModel(t)
	name := func(full string) string { return m.SymbolName(full) }

	// 默认:指定标的 + 名称 + 箭头 + 价格 + 涨跌幅;文字模式不显示图标(Tint 恒为假)。
	info := m.Tray(0)
	first := m.Prefs.Get().Pinned[0]
	if info.Title == "" || info.Tint {
		t.Fatalf("默认应是文字模式: %+v", info)
	}
	if !strings.Contains(info.Title, "%") || !strings.HasPrefix(info.Title, name(first)+" ") {
		t.Errorf("标题应以名称开头并含涨跌幅: %q", info.Title)
	}
	if !strings.ContainsAny(info.Title, "▲▼–") {
		t.Errorf("默认应带涨跌箭头: %q", info.Title)
	}
	if info.ToolTip == "" {
		t.Error("悬停提示不应为空")
	}

	// 名称标识:代码 / 不显示。
	m.UpdatePrefs(func(p *core.PrefsData) { p.MenuBarLabel = core.LabelCode })
	if got := m.Tray(0).Title; !strings.HasPrefix(got, "000001 ") {
		t.Errorf("代码标识应以代码开头: %q", got)
	}
	m.UpdatePrefs(func(p *core.PrefsData) { p.MenuBarLabel = core.LabelNone })
	if got := m.Tray(0).Title; strings.Contains(got, name(first)) || strings.Contains(got, "000001") {
		t.Errorf("不显示标识时不应含名称或代码: %q", got)
	}

	// 显示信息四选一。
	q, _ := m.Store.Quote(data.Symbol{Market: data.MarketSH, Code: "000001"})
	price := fmtPrice(q.Price, q.Decimals())
	pct := fmtPercent(q.ChangePercent())
	chg := fmtSigned(q.Change(), q.Decimals())
	m.UpdatePrefs(func(p *core.PrefsData) { p.TrayArrow = false })
	for metric, want := range map[core.TrayMetric]string{
		core.TrayMetricPricePct:  price + " " + pct,
		core.TrayMetricPrice:     price,
		core.TrayMetricPct:       pct,
		core.TrayMetricChangePct: chg + " " + pct,
	} {
		m.UpdatePrefs(func(p *core.PrefsData) { p.TrayMetric = metric })
		if got := m.Tray(0).Title; got != want {
			t.Errorf("显示信息 %s: 期望 %q,实际 %q", metric, want, got)
		}
	}

	// 箭头方向与行情涨跌一致。
	m.UpdatePrefs(func(p *core.PrefsData) { p.TrayArrow = true; p.TrayMetric = core.TrayMetricPct })
	arrow := map[data.Trend]string{data.TrendUp: "▲", data.TrendDown: "▼", data.TrendFlat: "–"}[q.Trend()]
	if got := m.Tray(0).Title; got != arrow+" "+pct {
		t.Errorf("箭头应为 %s: %q", arrow, got)
	}

	// 指定标的:显示指定的那一只;指定值失效时回落到第一只。
	m.UpdatePrefs(func(p *core.PrefsData) {
		p.TrayMetric = core.TrayMetricPricePct
		p.MenuBarLabel = core.LabelName
		p.Pinned = []string{"sh000001", "sz399001"}
		p.TraySymbol = "sz399001"
	})
	if got := m.Tray(0).Title; !strings.HasPrefix(got, "深证成指 ") || strings.Contains(got, "上证指数") {
		t.Errorf("应只显示指定的深证成指: %q", got)
	}

	// 轮播:每次只显示一只,按序号取模。
	m.UpdatePrefs(func(p *core.PrefsData) { p.TrayContent = core.TrayContentRotate })
	if !RotateEnabled(m.Prefs.Get()) {
		t.Fatal("两只且为轮播应启用轮播")
	}
	if a, b := m.Tray(0).Title, m.Tray(1).Title; a == b || strings.Contains(a, "深证成指") || strings.Contains(b, "上证指数") {
		t.Errorf("轮播应每次只显示一只: %q / %q", a, b)
	}
	if m.Tray(2).Title != m.Tray(0).Title {
		t.Error("轮播序号应按固定数量取模")
	}

	// 仅图标:标题为空;默认不着色,开启后按指定标的涨跌着色。
	m.UpdatePrefs(func(p *core.PrefsData) { p.TrayContent = core.TrayContentIcon; p.TraySymbol = "sh000001" })
	if got := m.Tray(0); got.Title != "" || got.Tint {
		t.Errorf("仅图标应无标题且默认不着色: %+v", got)
	}
	m.UpdatePrefs(func(p *core.PrefsData) { p.TrayIconTint = true })
	if got := m.Tray(0); got.Title != "" || !got.Tint || !got.HasQuote || got.Trend != q.Trend() {
		t.Errorf("着色应跟随指定标的: %+v", got)
	}

	// 无固定标的:回落到仅图标(状态项永不空白),悬停提示为空。
	m.UpdatePrefs(func(p *core.PrefsData) {
		p.TrayContent = core.TrayContentSymbol
		p.TrayIconTint = false
		p.Pinned = nil
	})
	if e := m.Tray(0); e.Title != "" || e.Tint {
		t.Errorf("无固定标的应回落为仅图标: %+v", e)
	}
}

// 固定标的时,「指定标的」模式下新固定的那一只成为显示对象;取消固定会回落。
func TestPinSelectsTraySymbol(t *testing.T) {
	m := newTestModel(t)
	m.UpdatePrefs(func(p *core.PrefsData) { p.Pinned = []string{"sh000001"}; p.TraySymbol = "sh000001" })
	m.TogglePinned("sz399001")
	if got := m.Prefs.Get().TraySymbol; got != "sz399001" {
		t.Fatalf("新固定的标的应成为显示对象: %q", got)
	}
	m.TogglePinned("sz399001")
	if got := m.Prefs.Get().TraySymbol; got != "sh000001" {
		t.Fatalf("取消固定后应回落到第一只: %q", got)
	}
}

// 无界面备份命令行:导出 → 导入(合并 / 替换)往返。
func TestHandleBackupArgs(t *testing.T) {
	m := newTestModel(t)
	path := t.TempDir() + "/b.json"
	handled, lines := m.HandleBackupArgs([]string{"--export-backup=" + path})
	if !handled || len(lines) != 1 || !strings.Contains(lines[0], "已导出") {
		t.Fatalf("导出失败: %v %v", handled, lines)
	}
	handled, lines = m.HandleBackupArgs([]string{"--import-backup=" + path, "--import-mode=replace"})
	if !handled || len(lines) != 1 || strings.Contains(lines[0], "失败") {
		t.Fatalf("导入失败: %v %v", handled, lines)
	}
	if h, _ := m.HandleBackupArgs([]string{"--show-main"}); h {
		t.Error("无关参数不应被当作备份命令")
	}
	_, lines = m.HandleBackupArgs([]string{"--import-backup=/不存在.json"})
	if len(lines) != 1 || !strings.Contains(lines[0], "导入失败") {
		t.Errorf("不存在的文件应提示导入失败: %v", lines)
	}
}

// 数据过期标记:只在「已有行情、刷新失败、且超过 20 秒」时出现;从未取到行情不加。
func TestTrayStale(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	last := now.Add(-time.Minute)
	cases := []struct {
		name string
		st   core.StoreStatus
		want bool
	}{
		{"正常", core.StoreStatus{Health: core.HealthOK, LastUpdate: last}, false},
		{"刚失败一次", core.StoreStatus{Health: core.HealthStale, LastUpdate: now.Add(-5 * time.Second)}, false},
		{"持续失败", core.StoreStatus{Health: core.HealthStale, LastUpdate: last}, true},
		{"从未取到行情", core.StoreStatus{Health: core.HealthOffline}, false},
	}
	for _, c := range cases {
		if got := isStale(c.st, now); got != c.want {
			t.Errorf("%s: 期望 %v,实际 %v", c.name, c.want, got)
		}
	}
}

// 轮播时每一只的标题补到同一估算宽度,切换时状态项不抖动;非轮播不补。
func TestTrayRotateWidthStable(t *testing.T) {
	m := newTestModel(t)
	m.UpdatePrefs(func(p *core.PrefsData) {
		p.Pinned = []string{"sh000001", "sz399001", "sh600519"}
		p.TrayContent = core.TrayContentRotate
	})
	var widths []float64
	for i := range 3 {
		widths = append(widths, titleWidth(m.Tray(i).Title))
	}
	for _, w := range widths {
		if d := w - widths[0]; d > 0.5 || d < -0.5 {
			t.Fatalf("轮播标题宽度应基本一致(±0.5em): %v", widths)
		}
	}
	m.UpdatePrefs(func(p *core.PrefsData) { p.TrayContent = core.TrayContentSymbol; p.TraySymbol = "sh000001" })
	if got := m.Tray(0).Title; strings.HasSuffix(got, "\u2002") {
		t.Errorf("指定标的不应补空格: %q", got)
	}
}

func TestPadTitle(t *testing.T) {
	if got := padTitle("abc", 0.5); got != "abc" {
		t.Errorf("已够宽不应补: %q", got)
	}
	if got := padTitle("上证指数", 6); !strings.HasSuffix(got, "\u2002\u2002\u2002\u2002") {
		t.Errorf("应补约 4 个 EN SPACE: %q", got)
	}
}
