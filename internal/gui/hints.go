package gui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/tags"
)

// hintTip 供 K 线副图指标按钮等复用:返回指标说明全文(Element.Tooltip 用)。
func hintTip(key string) func() string {
	return func() string {
		h, ok := tags.HintFor(key)
		if !ok {
			return ""
		}
		return hintPlainText(h)
	}
}

func hintPlainText(h tags.Hint) string {
	var b strings.Builder
	b.WriteString(h.Title)
	b.WriteString("\n\n")
	b.WriteString(h.What)
	if len(h.How) > 0 {
		b.WriteString("\n\n怎么参考:\n")
		for i, line := range h.How {
			if i > 0 {
				b.WriteString("\n")
			}
			b.WriteString("· ")
			b.WriteString(line)
		}
	}
	if strings.TrimSpace(h.Caution) != "" {
		b.WriteString("\n\n⚠ ")
		b.WriteString(h.Caution)
	}
	return b.String()
}

// hintLabel 指标名:细虚线下划线,悬停显示说明浮层(详情统计、面板标题等)。
func hintLabel(key, text string) {
	base := ui.Text(text).Style(
		s.FontSize(11), s.TextColor(colT2),
		s.DottedUnderline(true), s.DecorationColor(colT3.Alpha(.85)),
	)
	h, ok := tags.HintFor(key)
	if !ok {
		return
	}
	ui.TooltipBase(base, text, func(tip ui.Element) {
		hintPopover(tip, h, false)
	})
}

func tagHintBody(tip ui.Element, t tags.Tag, showTagNote bool) {
	tip.Style(s.MaxWidth(320), s.Padding(12), s.Gap(8), s.Radius(10),
		s.Background(colCard), s.BorderWidth(.5), s.BorderColor(colSep), s.FontSize(11.5))
	ui.Text(t.Name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(colT1))
	ui.Text(t.Why).Style(s.TextColor(colT2), s.LineHeight(1.45))
	if strings.TrimSpace(t.How) != "" {
		ui.Text("怎么参考").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colT2), s.MarginTop(2))
		ui.Text(t.How).Style(s.TextColor(colT2), s.LineHeight(1.45))
	}
	ui.Text("标签由本机根据日 K 数据计算,仅做定位用途,不构成投资建议。").
		Style(s.FontSize(10.5), s.TextColor(colT3), s.MarginTop(4))
	if showTagNote {
		ui.Text("技术指标判定 · 悬停看规则").Style(s.FontSize(10), s.TextColor(colT3))
	}
}

func hintPopover(tip ui.Element, h tags.Hint, showTagNote bool) {
	tip.Style(s.MaxWidth(300), s.Padding(12), s.Gap(6), s.Radius(10),
		s.Background(colCard), s.BorderWidth(.5), s.BorderColor(colSep), s.FontSize(11.5))
	ui.Text(h.Title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(colT1))
	ui.Text(h.What).Style(s.TextColor(colT2), s.LineHeight(1.45))
	if len(h.How) > 0 {
		ui.Text("怎么参考").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colT2), s.MarginTop(2))
		for _, line := range h.How {
			ui.Text("· "+line).Style(s.TextColor(colT2), s.LineHeight(1.4))
		}
	}
	if strings.TrimSpace(h.Caution) != "" {
		ui.Text("⚠ "+h.Caution).Style(s.FontSize(10.5), s.TextColor(colWarn), s.MarginTop(2))
	}
	_ = showTagNote
}
