package gui

import (
	"strings"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 菜单栏内容:默认固定标的、紧凑模式、代码标识、轮播、无固定标的。
func TestTrayInfo(t *testing.T) {
	m := newTestModel(t)

	// 默认:名称 + 价格 + 涨跌幅,且已有行情。
	info := m.Tray(0)
	if info.Empty || !info.HasQuote || info.Title == "" {
		t.Fatalf("默认应有标题与行情: %+v", info)
	}
	if !strings.Contains(info.Title, "%") || !strings.Contains(info.Title, m.SymbolName(m.Prefs.Get().Pinned[0])) {
		t.Errorf("标题应含名称与涨跌幅: %q", info.Title)
	}
	if info.ToolTip == "" {
		t.Error("悬停提示不应为空")
	}

	// 紧凑模式:不含名称。
	m.UpdatePrefs(func(p *core.PrefsData) { p.MenuBarCompact = true })
	compact := m.Tray(0).Title
	if strings.Contains(compact, m.SymbolName(m.Prefs.Get().Pinned[0])) {
		t.Errorf("紧凑模式不应含名称: %q", compact)
	}

	// 代码标识。
	m.UpdatePrefs(func(p *core.PrefsData) { p.MenuBarCompact = false; p.MenuBarLabel = core.LabelCode })
	if got := m.Tray(0).Title; !strings.HasPrefix(got, "000001 ") {
		t.Errorf("代码标识应以代码开头: %q", got)
	}

	// 多只:不轮播时全部显示;轮播时按序号只显示一只。
	m.UpdatePrefs(func(p *core.PrefsData) {
		p.MenuBarLabel = core.LabelName
		p.Pinned = []string{"sh000001", "sz399001"}
	})
	both := m.Tray(0).Title
	if !strings.Contains(both, "上证指数") || !strings.Contains(both, "深证成指") {
		t.Errorf("多只应同时显示: %q", both)
	}
	m.UpdatePrefs(func(p *core.PrefsData) { p.MenuBarRotate = true })
	if !RotateEnabled(m.Prefs.Get()) {
		t.Fatal("两只且开启轮播应启用轮播")
	}
	if a, b := m.Tray(0).Title, m.Tray(1).Title; a == b || strings.Contains(a, "深证成指") || strings.Contains(b, "上证指数") {
		t.Errorf("轮播应每次只显示一只: %q / %q", a, b)
	}
	if m.Tray(2).Title != m.Tray(0).Title {
		t.Error("轮播序号应按固定数量取模")
	}

	// 趋势:由第一只可见标的决定。
	q, _ := m.Store.Quote(data.Symbol{Market: data.MarketSH, Code: "000001"})
	if got := m.Tray(0).Trend; got != q.Trend() {
		t.Errorf("图标趋势应跟随第一只: %v != %v", got, q.Trend())
	}

	// 无固定标的:空标题 + 默认图标。
	m.UpdatePrefs(func(p *core.PrefsData) { p.Pinned = nil })
	if e := m.Tray(0); !e.Empty || e.Title != "" {
		t.Errorf("无固定标的应为 Empty: %+v", e)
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
