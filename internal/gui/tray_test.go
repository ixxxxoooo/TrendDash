package gui

import (
	"strings"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/brand"
	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 菜单栏内容:文字模式不带图标、指定标的、显示信息、名称标识、箭头、轮播、仅图标、无标的回落。
func TestTrayInfo(t *testing.T) {
	m := newTestModel(t)
	name := func(full string) string { return m.SymbolName(full) }

	// 默认:指定标的,只显示「价格 涨跌幅」(不带名称、不带箭头),按涨跌着色;
	// 文字模式不显示图标(Tint 恒为假)。
	info := m.Tray(0)
	first := m.Prefs.Get().Pinned[0]
	if info.Title == "" || info.Tint || len(info.Segs) == 0 {
		t.Fatalf("默认应是文字模式: %+v", info)
	}
	if !strings.Contains(info.Title, "%") || strings.Contains(info.Title, name(first)) || strings.ContainsAny(info.Title, "▲▼–") {
		t.Errorf("默认应只有价格与涨跌幅: %q", info.Title)
	}
	if segsText(info.Segs) != info.Title {
		t.Errorf("分段拼回应等于 Title: %q / %q", segsText(info.Segs), info.Title)
	}
	wantTone := map[data.Trend]brand.Tone{data.TrendUp: brand.ToneUp, data.TrendDown: brand.ToneDown, data.TrendFlat: brand.ToneFlat}
	sh := data.Symbol{Market: data.MarketSH, Code: "000001"}
	if q, ok := m.Store.Quote(sh); ok {
		for _, sg := range info.Segs {
			if sg.Text != " " && sg.Tone != wantTone[q.Trend()] {
				t.Errorf("行情文字应按涨跌着色: %+v", sg)
			}
		}
	}
	if info.ToolTip == "" {
		t.Error("悬停提示不应为空")
	}

	// 打开名称与箭头:名称用菜单栏文字色,箭头与行情着色。
	m.UpdatePrefs(func(p *core.PrefsData) { p.MenuBarLabel = core.LabelName; p.TrayArrow = true })
	info = m.Tray(0)
	if !strings.HasPrefix(info.Title, name(first)+" ") || !strings.ContainsAny(info.Title, "▲▼–") {
		t.Errorf("应以名称开头并带箭头: %q", info.Title)
	}
	if info.Segs[0].Tone != brand.ToneNeutral {
		t.Errorf("名称应是中性色: %+v", info.Segs[0])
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

// 轮播时画布统一撑到池内最宽那一只,切换时状态项宽度不变;非轮播不撑宽。
func TestTrayRotateWidthStable(t *testing.T) {
	m := newTestModel(t)
	m.UpdatePrefs(func(p *core.PrefsData) {
		p.Pinned = []string{"sh000001", "sz399001", "sh600519"}
		p.TrayContent = core.TrayContentRotate
		p.MenuBarLabel = core.LabelName
	})
	if !brand.FontsAvailable() {
		t.Skip("系统字体不可用")
	}
	first := m.Tray(0).MinWidth
	if first == 0 {
		t.Fatal("轮播应给出统一画布宽度")
	}
	widest := 0
	for i := range 3 {
		info := m.Tray(i)
		if info.MinWidth != first {
			t.Fatalf("各只的统一宽度应一致: %d vs %d", info.MinWidth, first)
		}
		widest = max(widest, brand.TextWidth(info.Segs))
	}
	if first != widest {
		t.Errorf("统一宽度应等于最宽一只: %d vs %d", first, widest)
	}
	m.UpdatePrefs(func(p *core.PrefsData) { p.TrayContent = core.TrayContentSymbol; p.TraySymbol = "sh000001" })
	if got := m.Tray(0).MinWidth; got != 0 {
		t.Errorf("指定标的不应撑宽: %d", got)
	}
}
