package gui

import (
	"fmt"
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// TrayInfo 是菜单栏常驻项要显示的内容:标题文字 + 图标趋势 + 悬停提示。
// 方案 C:图标为按涨跌着色的箭头,标题为等宽数字文字(系统不支持分段着色)。
type TrayInfo struct {
	// Title 菜单栏标题,如「上证指数 3,120.45 +0.52%」;无固定标的时为空。
	Title string
	// Trend 第一只可见标的的涨跌方向,决定图标箭头的方向与颜色。
	Trend data.Trend
	// HasQuote 是否至少有一只可见标的已有行情;false 时图标用中性色。
	HasQuote bool
	// Empty 没有任何固定标的:图标用默认折线模板图标,标题为空。
	Empty bool
	// ToolTip 悬停提示:每只固定标的一行完整信息。
	ToolTip string
	// RedUp / Stealth 当前偏好,决定图标配色。
	RedUp, Stealth bool
}

// RotateEnabled 是否需要 5 秒轮播(开启轮播且固定了多只)。
func RotateEnabled(p core.PrefsData) bool {
	return p.MenuBarRotate && len(p.Pinned) > 1
}

// Tray 根据当前偏好与行情生成菜单栏内容;rotate 为轮播序号。
// 只读核心层(线程安全),可在任意 goroutine 调用。
func (m *Model) Tray(rotate int) TrayInfo {
	p := m.Prefs.Get()
	info := TrayInfo{RedUp: p.RedUp, Stealth: p.Stealth}
	var syms []data.Symbol
	for _, full := range p.Pinned {
		if sym, ok := data.ParseSymbol(full); ok {
			syms = append(syms, sym)
		}
	}
	if len(syms) == 0 {
		info.Empty = true
		return info
	}

	visible := syms
	if RotateEnabled(p) {
		visible = []data.Symbol{syms[rotate%len(syms)]}
	}
	useName := p.MenuBarLabel == core.LabelName

	parts := make([]string, 0, len(visible))
	for i, sym := range visible {
		q, ok := m.Store.Quote(sym)
		if i == 0 {
			info.Trend = data.TrendFlat
			if ok {
				info.Trend = q.Trend()
				info.HasQuote = true
			}
		}
		parts = append(parts, m.trayPart(sym, q, ok, useName, p.MenuBarCompact))
	}
	info.Title = strings.Join(parts, "  ")

	lines := make([]string, 0, len(syms))
	for _, sym := range syms {
		q, ok := m.Store.Quote(sym)
		name := m.SymbolName(sym.Full())
		if !ok {
			lines = append(lines, fmt.Sprintf("%s  --", name))
			continue
		}
		lines = append(lines, fmt.Sprintf("%s  %s  %s", name, fmtPrice(q.Price, q.Decimals()), fmtPercent(q.ChangePercent())))
	}
	info.ToolTip = strings.Join(lines, "\n")
	return info
}

// trayPart 生成单只标的在标题里的文本:`[名称] 价格 涨跌幅`。
func (m *Model) trayPart(sym data.Symbol, q data.Quote, ok, useName, compact bool) string {
	price, pct := "--", "--"
	if ok {
		price = fmtPrice(q.Price, q.Decimals())
		pct = fmtPercent(q.ChangePercent())
	}
	if compact {
		return price + " " + pct
	}
	label := sym.DisplayCode()
	if useName {
		label = m.SymbolName(sym.Full())
	}
	return label + " " + price + " " + pct
}
