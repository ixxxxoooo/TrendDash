package gui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 通用小件:与 prototype/css/app.css 第 3 节「仿 macOS 原生控件」逐项对应。

// boolFn 是随信号变化的布尔值。
type boolFn = func() bool

func never() bool { return false }

// iconBtn 圆形图标按钮(对齐 prototype .ibtn:not(.glass)):默认透明,悬停/选中圆形淡底。
func iconBtn(name, tip string, active boolFn, click func()) ui.Element {
	if active == nil {
		active = never
	}
	return ui.ButtonBase().Label(tip).Tooltip(tip).OnClick(click).Style(
		s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(colT1), fadeColors, s.Hover(s.Background(colHover)),
		s.When(active, s.Background(colAccentSoft), s.TextColor(colAccent)),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
	).Children(func() {
		ui.Icon(icon(name)).Style(s.Width(15), s.Height(15))
	})
}

// plainIconBtn 小号圆形图标按钮(侧栏页脚删除等)。
func plainIconBtn(name, tip string, size float32, click func()) ui.Element {
	return ui.ButtonBase().Label(tip).Tooltip(tip).OnClick(click).Style(
		s.Width(22), s.Height(22), s.Radius(11), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(colT2), fadeColors, s.Hover(s.Background(colHover)),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
	).Children(func() {
		ui.Icon(icon(name)).Style(s.Width(size), s.Height(size))
	})
}

// 按钮种类。
type btnKind int

const (
	btnNormal btnKind = iota
	btnPrimary
	btnDanger
	btnPlain
)

// btnOpt 按钮选项。
type btnOpt struct {
	kind     btnKind
	small    bool
	large    bool
	disabled boolFn
	grow     bool
}

// textBtn 文字按钮:高 26、圆角 7、0.5px 描边;primary 为强调色实心。
func textBtn(label string, o btnOpt, click func()) ui.Element {
	h, px, fsz := float32(26), float32(12), float32(12.5)
	if o.small {
		h, px, fsz = 22, 8, 11.5
	}
	if o.large {
		h, px, fsz = 32, 18, 13.5
	}
	dis := o.disabled
	if dis == nil {
		dis = never
	}
	st := s.Of(
		s.Height(h), s.PaddingX(px), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
		s.FontSize(fsz), s.NoWrap(true), s.NoShrink(true), s.Cursor(s.CursorPointer),
		s.When(dis, s.Opacity(.4)),
	)
	switch o.kind {
	case btnPrimary:
		st = s.Of(st, s.Background(colAccent), s.TextColor(colWhite), s.BorderWidth(0),
			fadeColors, s.Hover(s.Background(s.LightDark(s.Hex("#0a6fe0"), s.Hex("#3a9bff")))))
	case btnDanger:
		st = s.Of(st, s.Background(s.LightDark(s.Hex("#ffffff"), rgba(255, 255, 255, .1))), s.TextColor(colDanger),
			s.BorderWidth(.5), s.BorderColor(colSep), fadeColors, s.Hover(s.Background(colHover)))
	case btnPlain:
		st = s.Of(st, s.Background(s.Transparent), s.TextColor(colT1), s.BorderWidth(0), fadeColors, s.Hover(s.Background(colHover)))
	default:
		st = s.Of(st, s.Background(s.LightDark(s.Hex("#ffffff"), rgba(255, 255, 255, .1))), s.TextColor(colT1),
			s.BorderWidth(.5), s.BorderColor(colSep),
			s.Shadow(s.BoxShadow{Y: .5, Blur: 1, Color: s.LightDark(rgba(0, 0, 0, .08), s.Transparent)}),
			fadeColors, s.Hover(s.Background(s.LightDark(s.Hex("#f4f4f6"), rgba(255, 255, 255, .14)))))
	}
	if o.grow {
		st = s.Of(st, s.Grow(1))
	}
	return ui.ButtonBase().Label(label).OnClick(func() {
		if !dis() {
			click()
		}
	}).Style(st).Children(func() { ui.Text(label) })
}

// segOpt 分段控件的一个选项。
type segOpt struct {
	Value string
	Title string
}

// segmented 分段控件:chip 底、圆角 8、内边距 2;选中项白底带阴影。
func segmented(opts []segOpt, get func() string, set func(string)) ui.Element {
	return segmentedPad(opts, get, set, 12)
}

// segmentedPad 同 segmented,可指定每个选项的横向内边距(图表头里选项多,用紧凑版)。
func segmentedPad(opts []segOpt, get func() string, set func(string), padX float32) ui.Element {
	return ui.Row().Style(
		s.Background(colChip), s.Radius(8), s.Padding(2), s.Gap(2), s.NoShrink(true), s.Align(s.Center),
	).Children(func() {
		for _, o := range opts {
			on := func() bool { return get() == o.Value }
			ui.ButtonBase().Label(o.Title).OnClick(func() { set(o.Value) }).Style(
				s.PaddingX(padX), s.PaddingY(3), s.Radius(6), s.FontSize(12), s.NoWrap(true),
				s.TextColor(colT1), s.Cursor(s.CursorPointer), s.Justify(s.Center), s.Align(s.Center),
				s.When(on, s.Background(s.LightDark(rgba(255, 255, 255, 1), rgba(255, 255, 255, .18))), s.FontWeight(s.Medium),
					s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: rgba(0, 0, 0, .18)})),
			).Children(func() { ui.Text(o.Title) })
		}
	})
}

// switchBtn 开关:38x22 胶囊,开启为系统绿;白色圆形滑块。
func switchBtn(label string, get boolFn, set func(bool)) ui.Element {
	return ui.ButtonBase().Label(label).Role(ui.RoleSwitch).Checked(get).OnClick(func() { set(!get()) }).Style(
		s.Width(38), s.Height(22), s.Radius(11), s.NoShrink(true), s.Cursor(s.CursorPointer),
		s.Position(s.Relative), s.Background(colChip),
		s.When(get, s.Background(colSysGreen)),
	).Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(2), s.Width(18), s.Height(18), s.Radius(9), s.Background(colWhite),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: rgba(0, 0, 0, .3)}),
			s.Left(func() s.Length {
				if get() {
					return s.Px(18)
				}
				return s.Px(2)
			}),
		)
	})
}

// chip 小胶囊标签:选中为强调色柔和底 + 加粗。
func chip(label string, on boolFn, click func()) ui.Element {
	if on == nil {
		on = never
	}
	return ui.ButtonBase().Label(label).OnClick(click).Style(
		s.PaddingX(10), s.PaddingY(2), s.Radius(99), s.FontSize(11), s.NoWrap(true), s.NoShrink(true),
		s.Background(colChip), s.TextColor(colT2), s.Cursor(s.CursorPointer),
		fadeColors, s.Hover(s.Background(colHover)),
		s.When(on, s.Background(colAccentSoft), s.TextColor(colAccent), s.FontWeight(s.Semibold)),
	).Children(func() { ui.Text(label) })
}

// kindTag 板块小标签(创业板/科创板/ETF/指数/期货 …),主板不显示。
func kindTag(k data.Kind) {
	t := kindTagText(k)
	if t == "" {
		return
	}
	ui.Text(t).Style(
		s.FontSize(9.5), s.PaddingX(5), s.Radius(4), s.Background(colChip), s.TextColor(colT2),
		s.LineHeight(1.5), s.NoWrap(true), s.NoShrink(true),
	)
}

// kindTagText 板块标签文字。
func kindTagText(k data.Kind) string {
	switch k {
	case data.KindGem, data.KindStar, data.KindBeijing, data.KindETF, data.KindIndex, data.KindFuture:
		return k.Title()
	}
	return ""
}

// statusDot 8px 状态圆点。
func statusDot(c func() s.Color) ui.Element {
	return ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.NoShrink(true), s.Background(c))
}

// hairline 0.5px 分隔线(横向)。
func hairline() ui.Element {
	return ui.Box().Style(s.Height(.5), s.Width(s.Fill), s.Background(colSep), s.NoShrink(true))
}

// changeBadge 涨跌幅徽章:最小宽 62、圆角 6,涨/跌/平为实色底 + 白字。
func (m *Model) changeBadge(vm interface{ Get() QuoteVM }) ui.Element {
	return ui.Text(m.quoteText(vm, fPct)).Style(
		s.MinWidth(62), s.TextAlign(s.Center), s.PaddingY(3), s.Radius(6), s.NoShrink(true),
		s.TextColor(colWhite), s.FontSize(12), s.FontWeight(s.Semibold), tnum, s.NoWrap(true),
		s.Background(func() s.Color {
			if t := vm.Get().trend(fPct); t != data.TrendFlat {
				return m.trendColor(t)
			}
			return colFlatBadge
		}),
	)
}

// numText 数字文本:等宽数字、随行情更新。
func numText(txt func() string, color func() s.Color, extra ...s.Attr) ui.Element {
	return ui.Text(txt).Style(s.Of(tnum, s.TextColor(color), s.NoWrap(true), s.Of(extra...)))
}
