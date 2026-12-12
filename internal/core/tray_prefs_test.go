package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 1.0 的偏好文件(只有紧凑 / 轮播)应迁移到新的菜单栏选项,且新开关取默认值。
func TestLegacyTrayPrefsMigrate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "prefs.json")
	legacy := `{"refreshInterval":5,"redUp":true,"menuBarLabel":"code","menuBarCompact":true,"menuBarRotate":true,"pinnedSymbols":["sh000001","sz399001"]}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := NewPrefs(path)
	if err != nil {
		t.Fatal(err)
	}
	d := p.Get()
	if d.TrayContent != TrayContentRotate {
		t.Errorf("轮播应迁移为显示内容「轮播」: %q", d.TrayContent)
	}
	if d.MenuBarLabel != LabelNone {
		t.Errorf("紧凑应迁移为名称标识「不显示」: %q", d.MenuBarLabel)
	}
	if d.TrayArrow || d.TrayMetric != TrayMetricPricePct {
		t.Errorf("新选项应取默认值: arrow=%v metric=%q", d.TrayArrow, d.TrayMetric)
	}
	if d.MenuBarCompact || d.MenuBarRotate {
		t.Error("旧字段归一化后应清零")
	}
	if d.TraySymbol != "sh000001" {
		t.Errorf("指定标的应回落到第一只: %q", d.TraySymbol)
	}
}

// 指定标的必须在菜单栏标的里;取消固定后回落;超出上限挤掉最早的。
func TestTraySymbolFollowsPinned(t *testing.T) {
	p, _ := NewPrefs("")
	p.Update(func(d *PrefsData) { d.Pinned = []string{"sh000001", "sz399001"}; d.TraySymbol = "sz399001" })
	if p.Get().TraySymbol != "sz399001" {
		t.Fatal("有效的指定标的应保留")
	}
	p.Update(func(d *PrefsData) { d.Pinned = []string{"sh000001"} })
	if p.Get().TraySymbol != "sh000001" {
		t.Fatalf("指定标的被取消固定后应回落: %q", p.Get().TraySymbol)
	}
	p.Update(func(d *PrefsData) { d.Pinned = nil })
	if p.Get().TraySymbol != "" {
		t.Fatal("没有标的时指定值应清空")
	}
	p.Update(func(d *PrefsData) { d.TrayContent = "乱写"; d.TrayMetric = "乱写" })
	if d := p.Get(); d.TrayContent != TrayContentSymbol || d.TrayMetric != TrayMetricPricePct {
		t.Errorf("非法取值应回落默认: %+v", d)
	}
	for _, full := range []string{"sh000001", "sh600519", "sz399001", "sz399006", "sh000300", "sh588170"} {
		sym, _ := data.ParseSymbol(full)
		p.TogglePinned(sym)
	}
	if got := len(p.Get().Pinned); got != MaxPinned {
		t.Errorf("固定数量应被限制为 %d,实际 %d", MaxPinned, got)
	}
}

// 备份往返:新选项能完整恢复;导出时同时写入旧版字段,旧版本读取也能得到合理结果。
func TestTrayPrefsBackupRoundTrip(t *testing.T) {
	src, _ := NewPrefs("")
	src.Update(func(d *PrefsData) {
		d.Pinned = []string{"sh000001", "sz399001"}
		d.TrayContent = TrayContentRotate
		d.TraySymbol = "sz399001"
		d.TrayMetric = TrayMetricChangePct
		d.MenuBarLabel = LabelNone
		d.TrayArrow = false
		d.TrayIconTint = true
	})
	s := src.exportSettings()
	if s.MenuBarCompact == nil || !*s.MenuBarCompact || s.MenuBarRotate == nil || !*s.MenuBarRotate {
		t.Error("导出应同时写入旧版字段 compact / rotate")
	}
	if s.MenuBarLabel == nil || *s.MenuBarLabel != "name" {
		t.Error("旧版 menuBarLabel 只能是 name / code")
	}
	raw, _ := json.Marshal(s)
	var back BackupSettings
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	dst, _ := NewPrefs("")
	dst.applyImportedSettings(back)
	got, want := dst.Get(), src.Get()
	if got.TrayContent != want.TrayContent || got.TraySymbol != want.TraySymbol || got.TrayMetric != want.TrayMetric ||
		got.MenuBarLabel != want.MenuBarLabel || got.TrayArrow != want.TrayArrow || got.TrayIconTint != want.TrayIconTint {
		t.Errorf("往返不一致:\n got=%+v\nwant=%+v", got, want)
	}

	// 只有旧版字段的备份(1.0 / Swift 版导出):紧凑与轮播应迁移。
	old := BackupSettings{MenuBarCompact: boolPtr(true), MenuBarRotate: boolPtr(true), PinnedSymbols: []string{"sh000001", "sz399001"}}
	dst2, _ := NewPrefs("")
	dst2.applyImportedSettings(old)
	if d := dst2.Get(); d.MenuBarLabel != LabelNone || d.TrayContent != TrayContentRotate {
		t.Errorf("旧版字段应迁移: label=%q content=%q", d.MenuBarLabel, d.TrayContent)
	}
}

// 新默认:菜单栏文字只显示「价格 涨跌幅」,名称与箭头都关;已是 schema 2 的用户选择不再被迁移覆盖。
func TestTrayPrefsSchema2(t *testing.T) {
	d := defaultPrefsData()
	if d.MenuBarLabel != LabelNone || d.TrayArrow || d.Schema != prefsSchema {
		t.Errorf("默认应不显示名称与箭头: %+v", d)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "prefs.json")
	// 开发期的 1.1 偏好(无 schema):名称 + 箭头 → 一次性迁移为新风格。
	old := `{"refreshInterval":3,"menuBarLabel":"name","trayContent":"symbol","trayMetric":"pricePct","trayArrow":true,"pinnedSymbols":["sh000001"]}`
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	p, _ := NewPrefs(path)
	if g := p.Get(); g.MenuBarLabel != LabelNone || g.TrayArrow || g.Schema != prefsSchema {
		t.Fatalf("旧偏好应迁移到新风格: %+v", g)
	}
	// 迁移后用户再打开名称,重启后保持。
	p.Update(func(d *PrefsData) { d.MenuBarLabel = LabelName; d.TrayArrow = true })
	p2, _ := NewPrefs(path)
	if g := p2.Get(); g.MenuBarLabel != LabelName || !g.TrayArrow {
		t.Errorf("迁移只应执行一次: %+v", g)
	}
}
