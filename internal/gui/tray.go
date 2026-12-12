package gui

import (
	"fmt"
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// TrayInfo 是菜单栏常驻项要显示的内容。
//
// 规则:文字与图标互斥——Title 非空时只显示文字(不带任何图标);
// Title 为空时只显示品牌图标(可选按涨跌着色)。
type TrayInfo struct {
	// Title 文字模式下的菜单栏标题,如「上证指数 ▲ 3,120.45 +0.52%」;仅图标模式为空。
	Title string
	// Trend 图标模式下着色依据标的的涨跌方向。
	Trend data.Trend
	// HasQuote 着色依据标的是否已有行情;false 时图标用中性色。
	HasQuote bool
	// Tint 图标是否按涨跌着色(仅图标模式且用户开启时为真)。
	Tint bool
	// ToolTip 悬停提示:每只菜单栏标的一行完整信息。
	ToolTip string
	// RedUp / Stealth 当前偏好,决定着色图标的配色。
	RedUp, Stealth bool
}

// RotateEnabled 是否需要 5 秒轮播(显示内容为轮播且菜单栏标的不少于 2 只)。
func RotateEnabled(p core.PrefsData) bool {
	return p.TrayContent == core.TrayContentRotate && len(p.Pinned) > 1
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
	info.ToolTip = m.trayToolTip(syms)

	// 没有任何菜单栏标的时回落到仅图标,保证状态项永远可见。
	if len(syms) == 0 {
		return info
	}
	shown := m.traySymbol(p, syms)
	switch p.TrayContent {
	case core.TrayContentIcon:
		if p.TrayIconTint {
			info.Tint = true
			info.Trend, info.HasQuote = m.trendOf(shown)
		}
		return info
	case core.TrayContentRotate:
		shown = syms[rotate%len(syms)]
	}
	info.Title = m.trayTitle(shown, p)
	return info
}

// traySymbol 「指定标的」模式要显示的那一只;设置里的值失效时取第一只。
func (m *Model) traySymbol(p core.PrefsData, syms []data.Symbol) data.Symbol {
	for _, s := range syms {
		if s.Full() == p.TraySymbol {
			return s
		}
	}
	return syms[0]
}

// trendOf 返回标的的涨跌方向与是否已有行情。
func (m *Model) trendOf(sym data.Symbol) (data.Trend, bool) {
	q, ok := m.Store.Quote(sym)
	if !ok {
		return data.TrendFlat, false
	}
	return q.Trend(), true
}

// trayToolTip 每只菜单栏标的一行「名称 价格 涨跌幅」。
func (m *Model) trayToolTip(syms []data.Symbol) string {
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
	return strings.Join(lines, "\n")
}

// trayTitle 生成单只标的的菜单栏文字:`[名称] [▲▼] 信息`。
func (m *Model) trayTitle(sym data.Symbol, p core.PrefsData) string {
	q, ok := m.Store.Quote(sym)
	parts := make([]string, 0, 4)
	switch p.MenuBarLabel {
	case core.LabelNone:
	case core.LabelCode:
		parts = append(parts, sym.DisplayCode())
	default:
		parts = append(parts, m.SymbolName(sym.Full()))
	}
	if p.TrayArrow && ok {
		parts = append(parts, arrowOf(q.Trend()))
	}
	parts = append(parts, trayMetricText(q, ok, p.TrayMetric))
	return strings.Join(parts, " ")
}

// arrowOf 涨跌方向字符:文字无法着色,用符号表达方向(色盲友好)。
func arrowOf(t data.Trend) string {
	switch t {
	case data.TrendUp:
		return "▲"
	case data.TrendDown:
		return "▼"
	}
	return "–"
}

// trayMetricText 按「显示信息」选项拼出行情文字;没有行情时用 -- 占位。
func trayMetricText(q data.Quote, ok bool, metric core.TrayMetric) string {
	if !ok {
		switch metric {
		case core.TrayMetricPrice, core.TrayMetricPct:
			return "--"
		}
		return "-- --"
	}
	price := fmtPrice(q.Price, q.Decimals())
	pct := fmtPercent(q.ChangePercent())
	switch metric {
	case core.TrayMetricPrice:
		return price
	case core.TrayMetricPct:
		return pct
	case core.TrayMetricChangePct:
		return fmtSigned(q.Change(), q.Decimals()) + " " + pct
	}
	return price + " " + pct
}
