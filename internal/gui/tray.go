package gui

import (
	"fmt"
	"strings"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/brand"
	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// TrayInfo 是菜单栏常驻项要显示的内容。
//
// 规则:文字与图标互斥——文字模式只显示文字(不带任何图标);
// 仅图标模式只显示品牌图标(可选按涨跌着色)。
//
// 文字模式下标题要按涨跌着色(红 / 绿),而系统托盘标题是不能局部着色的纯文本,
// 所以实际显示的是 Segs 渲染出的位图;Title 是同一内容的纯文本,
// 用于系统字体缺失时的回退与测试。
type TrayInfo struct {
	// Title 文字模式下的菜单栏标题纯文本,如「上证指数 ▲ 3,120.45 +0.52%」;仅图标模式为空。
	Title string
	// Segs 与 Title 同内容,按色调分段;仅图标模式为空。
	Segs []brand.Seg
	// MinWidth 轮播时池内最宽那一只的画布宽度(像素),切换时状态项宽度不变;非轮播为 0。
	MinWidth int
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
	// Stale 显示的是过期数据(已有行情但持续刷新失败);文字模式下标题末尾会带 ⚠︎。
	Stale bool
}

// staleAfter 刷新持续失败超过多久才认为数据过期(避免单次抖动就出现 ⚠︎)。
const staleAfter = 20 * time.Second

// staleMark 数据过期标记。托盘标题是纯文本,没法变灰或加红点,只能用字符。
const staleMark = "⚠︎"

// isStale 已有行情、最近一次刷新失败,且距上次成功超过 staleAfter。
// 从未取到行情(HealthOffline)不算:标题里的「--」已经说明没有数据。
func isStale(st core.StoreStatus, now time.Time) bool {
	return st.Health == core.HealthStale && !st.LastUpdate.IsZero() && now.Sub(st.LastUpdate) > staleAfter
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
	status := m.Store.Status()
	info.Stale = isStale(status, time.Now())
	info.ToolTip = m.trayToolTip(syms)
	if info.Stale {
		info.ToolTip = "行情暂不可用 · 显示 " + fmtClock(status.LastUpdate) + " 的数据\n" + info.ToolTip
	}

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
	info.Segs = m.traySegs(shown, p, info.Stale)
	info.Title = segsText(info.Segs)
	if p.TrayContent == core.TrayContentRotate && len(syms) > 1 {
		// 轮播:画布统一撑到池内最宽那一只,切换时状态项宽度不变,不会把菜单栏里别的图标挤得抖动。
		for _, sym := range syms {
			info.MinWidth = max(info.MinWidth, brand.TextWidth(m.traySegs(sym, p, info.Stale)))
		}
	}
	return info
}

// segsText 把分段文字拼回纯文本。
func segsText(segs []brand.Seg) string {
	var b strings.Builder
	for _, sg := range segs {
		b.WriteString(sg.Text)
	}
	return b.String()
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

// traySegs 生成单只标的的菜单栏文字:`[名称] [▲▼] 信息 [⚠︎]`。
// 名称用菜单栏文字色,箭头与行情按涨跌着色,过期标记用警示橙。
func (m *Model) traySegs(sym data.Symbol, p core.PrefsData, stale bool) []brand.Seg {
	q, ok := m.Store.Quote(sym)
	tone := brand.ToneFlat
	if ok {
		switch q.Trend() {
		case data.TrendUp:
			tone = brand.ToneUp
		case data.TrendDown:
			tone = brand.ToneDown
		}
	}
	var segs []brand.Seg
	add := func(text string, t brand.Tone) {
		if len(segs) > 0 {
			segs = append(segs, brand.Seg{Text: " ", Tone: brand.ToneNeutral})
		}
		segs = append(segs, brand.Seg{Text: text, Tone: t})
	}
	switch p.MenuBarLabel {
	case core.LabelNone:
	case core.LabelCode:
		add(sym.DisplayCode(), brand.ToneNeutral)
	default:
		add(m.SymbolName(sym.Full()), brand.ToneNeutral)
	}
	if p.TrayArrow && ok {
		add(arrowOf(q.Trend()), tone)
	}
	add(trayMetricText(q, ok, p.TrayMetric), tone)
	if stale {
		add(staleMark, brand.ToneWarn)
	}
	return segs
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
