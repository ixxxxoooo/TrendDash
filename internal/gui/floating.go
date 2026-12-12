package gui

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 悬浮迷你窗:胶囊 / 迷你列表 / 卡片三种形态,带分类面板。
// 对应 prototype 的 TD.floatHtml 与 FloatingViews.swift、FloatingCategoryView.swift。

// 悬浮窗尺寸规则(单位 DIP)。
const (
	floatRadius        = 12
	floatListRowH      = 30
	floatExpandedExtra = 96
	// floatResizeShrinkDelay 收起时等卡片动画跑完再缩窗口。
	floatResizeShrinkDelay = floatCardMotionDur + 60*time.Millisecond
	floatCatWidth          = 124
	floatCatGap            = 8
	floatDragSlop          = 4 // 按住移动超过这么多 pt 才算拖动
	floatCatRowH           = 26
	// FloatingCategoryAll 「全部自选」分类的特殊标识。
	FloatingCategoryAll = "all"
)

// colFloat 悬浮窗底色(叠加用户设置的不透明度)。
var colFloat = s.LightDark(rgba(250, 250, 252, 1), rgba(44, 44, 48, 1))

// FloatSize 悬浮窗主体(卡片)的内容尺寸。
func FloatSize(style core.FloatingStyle, count int, expanded bool) (w, h float32) {
	switch style {
	case core.StyleCapsule:
		return 232, 34
	case core.StyleCard:
		return 206, 132
	}
	rows := min(max(count, 1), 8)
	h = float32(rows)*floatListRowH + 12
	if expanded {
		h += floatExpandedExtra
	}
	return 280, h
}

// FloatWindowSize 含分类面板的窗口尺寸:面板展开时向左加宽,高度取两者较大者。
func FloatWindowSize(cardW, cardH float32, catRows int) (w, h float32) {
	if catRows <= 0 {
		return cardW, cardH
	}
	// 分类面板直接列出全部分类(有多少列多少,不出现滚动条),所以高度随分类数线性增长。
	catH := float32(catRows)*floatCatRowH + 12
	return cardW + floatCatWidth + floatCatGap, max(cardH, catH)
}

// FloatingSymbols 悬浮窗监控的标的:选了分类则取该分类;否则取手动勾选;都没有取第一个分组前 6 只。
func (m *Model) FloatingSymbols() []string {
	p := m.PrefsSig.Get()
	groups := m.GroupsSig.Get()
	var all []string
	seen := map[string]bool{}
	for _, g := range groups {
		for _, it := range g.Items {
			if f := it.Symbol.Full(); !seen[f] {
				seen[f] = true
				all = append(all, f)
			}
		}
	}
	if id := p.FloatingGroupID; id != "" {
		if id == FloatingCategoryAll {
			return all
		}
		for _, g := range groups {
			if g.ID == id {
				var out []string
				for _, it := range g.Items {
					out = append(out, it.Symbol.Full())
				}
				return out
			}
		}
	}
	var chosen []string
	for _, f := range p.FloatingSymbols {
		if seen[f] {
			chosen = append(chosen, f)
		}
	}
	if len(chosen) > 0 {
		return chosen
	}
	if len(groups) > 0 {
		var out []string
		for _, it := range groups[0].Items {
			if len(out) == 6 {
				break
			}
			out = append(out, it.Symbol.Full())
		}
		return out
	}
	return nil
}

// floatState 悬浮窗的局部界面状态。
type floatState struct {
	cycle    *ui.Signal[int]    // 胶囊 / 卡片当前显示第几只
	hovered  *ui.Signal[bool]   // 鼠标是否在主体上
	catOpen  *ui.Signal[bool]   // 分类面板是否展开
	catHover *ui.Signal[bool]   // 鼠标是否在分类面板上
	hoverSym *ui.Signal[string] // 迷你列表里点击展开的标的(名字沿用旧版,现在只由点击决定)
}

// FloatingView 返回悬浮窗的视图构造函数。
func (m *Model) FloatingView() func() {
	return func() {
		c := ui.Current()
		m.installTheme(c)
		st := &floatState{
			cycle: ui.NewSignal(0), hovered: ui.NewSignal(false), catOpen: ui.NewSignal(false),
			catHover: ui.NewSignal(false), hoverSym: ui.NewSignal(""),
		}
		syms := ui.NewMemoFunc(m.FloatingSymbols, func(a, b []string) bool { return equalStrings(a, b) })
		style := ui.NewMemo(func() core.FloatingStyle { return m.PrefsSig.Get().FloatingStyle })
		catRows := func() int { return 2 + len(m.GroupsSig.Get()) }

		// 换分类时回到第一只并收起展开行。
		ui.Watch(func() string { return m.PrefsSig.Get().FloatingGroupID }, func(_, _ string) {
			st.cycle.Set(0)
			st.hoverSym.Set("")
		})
		ui.Watch(func() string { return strings.Join(syms.Get(), ",") }, func(_, _ string) {
			if !contains(syms.Peek(), st.hoverSym.Peek()) {
				st.hoverSym.Set("")
			}
		})

		cardSize := ui.NewMemoFunc(func() [2]float32 {
			list := syms.Get()
			expanded := style.Get() == core.StyleList && st.hoverSym.Get() != "" && contains(list, st.hoverSym.Get())
			w, h := FloatSize(style.Get(), len(list), expanded)
			return [2]float32{w, h}
		}, func(a, b [2]float32) bool { return a == b })
		winSize := ui.NewMemoFunc(func() [2]float32 {
			cs := cardSize.Get()
			rows := 0
			if st.catOpen.Get() {
				rows = catRows()
			}
			w, h := FloatWindowSize(cs[0], cs[1], rows)
			return [2]float32{w, h}
		}, func(a, b [2]float32) bool { return a == b })
		// 窗口尺寸变化时通知控制器调整(保持右上角不动)。
		// 窗口是原生的,没法跟着内容做动画:变高(展开)时先把窗口撑大,卡片再慢慢长出来;
		// 变矮(收起)时等卡片收完再缩窗口,否则窗口会比内容先缩,把正在收起的内容截掉。
		var (
			cancelResize func()
			curW, curH   float32
		)
		ui.Effect(func() {
			sz := winSize.Get()
			if cancelResize != nil {
				cancelResize()
				cancelResize = nil
			}
			apply := func() {
				curW, curH = sz[0], sz[1]
				if m.Hooks.ResizeFloating != nil {
					m.Hooks.ResizeFloating(sz[0], sz[1])
				}
			}
			if curH > 0 && sz[0] == curW && sz[1] < curH {
				cancelResize = c.After(floatResizeShrinkDelay, apply)
				return
			}
			apply()
		})

		// 鼠标离开主体与分类面板 0.6 秒后自动收起分类面板。
		var cancelCollapse func()
		scheduleCollapse := func() {
			if cancelCollapse != nil {
				cancelCollapse()
				cancelCollapse = nil
			}
			if !st.catOpen.Peek() || st.hovered.Peek() || st.catHover.Peek() {
				return
			}
			cancelCollapse = c.After(600*time.Millisecond, func() {
				if !st.hovered.Peek() && !st.catHover.Peek() {
					st.catOpen.Set(false)
				}
			})
		}

		c.Root().Style(s.Background(s.Transparent), s.TextColor(colT1))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Align(s.Start), s.Gap(floatCatGap)).Children(func() {
			ui.Show(st.catOpen.Get, func() {
				m.floatCategory(st, catRows, func(in bool) {
					st.catHover.Set(in)
					scheduleCollapse()
				})
			})
			m.floatCard(c, st, syms, style, cardSize, func(in bool) {
				st.hovered.Set(in)
				scheduleCollapse()
			})
		})
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// floatCard 悬浮窗主体。
func (m *Model) floatCard(c *ui.Context, st *floatState, syms *ui.Memo[[]string], style *ui.Memo[core.FloatingStyle],
	size *ui.Memo[[2]float32], onHover func(bool)) {
	cur := func() string {
		list := syms.Get()
		if len(list) == 0 {
			return ""
		}
		return list[st.cycle.Get()%len(list)]
	}
	// 点击轮换下一只,双击打开主面板定位到当前这只;按住拖动则移动悬浮窗(见 floatPointer)。
	cycleOnPointer := m.floatPointer(func(clicks int) {
		n := len(syms.Peek())
		if n == 0 {
			return
		}
		if clicks >= 2 {
			st.cycle.Update(func(i int) int { return (i - 1 + n) % n })
			if m.Hooks.OpenMain != nil {
				m.Hooks.OpenMain(syms.Peek()[st.cycle.Peek()%n])
			}
			return
		}
		st.cycle.Update(func(i int) int { return (i + 1) % n })
	})
	opaque := func() float64 { return m.PrefsSig.Get().FloatingOpacity }
	faded := ui.NewMemo(func() bool {
		return m.PrefsSig.Get().FloatingFade && !st.hovered.Get() && !st.catHover.Get()
	})

	ui.Box().Style(
		s.Width(func() s.Length { return s.Px(size.Get()[0]) }),
		s.Height(func() s.Length { return s.Px(size.Get()[1]) }),
		s.NoShrink(true), s.Position(s.Relative), s.Radius(floatRadius), s.Overflow(s.Clip),
		ui.Animate(floatCardMotion),
		s.Background(func() s.Color { return colFloat.Alpha(float32(opaque())) }),
		s.BorderWidth(.5), s.BorderColor(s.LightDark(rgba(0, 0, 0, .12), rgba(255, 255, 255, .16))),
		s.Opacity(func() float32 {
			if faded.Get() {
				return .72
			}
			return 1
		}),
	).OnHover(onHover).OnPointer(m.floatPointer(nil)).ContextMenu(func(menu *ui.Menu) { m.floatMenu(menu, c) }).Children(func() {
		ui.Show(func() bool { return len(syms.Get()) == 0 }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(func() string {
					if m.PrefsSig.Get().FloatingGroupID == "" {
						return "暂无标的,请先添加自选"
					}
					return "该分类暂无标的"
				}).Style(s.FontSize(11), s.TextColor(colT2))
			})
		}, func() {
			ui.DynamicOn(style.Get, func(sty core.FloatingStyle) {
				switch sty {
				case core.StyleCapsule:
					m.floatCapsule(st, syms, cur, cycleOnPointer)
				case core.StyleCard:
					m.floatCardBody(st, syms, cur, cycleOnPointer)
				default:
					m.floatList(st, syms)
				}
			})
		})
		// 悬停(或分类面板展开)时右上角的小按钮。
		ui.Show(func() bool { return st.hovered.Get() || st.catOpen.Get() }, func() {
			ui.Row().Style(s.Position(s.Absolute), s.Top(5), s.Right(5), s.Gap(4)).Children(func() {
				floatMiniBtn("grid", "切换分类", func() bool { return st.catOpen.Get() }, func() { st.catOpen.Update(func(b bool) bool { return !b }) })
				ui.Show(func() bool { return style.Get() != core.StyleCapsule }, func() {
					floatMiniBtn("x", "关闭悬浮窗", nil, func() {
						m.UpdatePrefs(func(p *core.PrefsData) { p.FloatingVisible = false })
					})
				})
			})
		})
	})
}

// floatPointer 悬浮窗里所有可点区域共用的指针处理:
// 按住并移动超过 4pt 就是「拖动」,移动整个悬浮窗,松手不触发点击;没移动就在松手时算一次点击(带连击数)。
// 点击放到松手时才执行,这样一次拖动不会先误触发「展开 / 轮换」。onClick 为 nil 时只负责拖动(空白处)。
func (m *Model) floatPointer(onClick func(clicks int)) func(ui.PointerEvent) {
	var down, dragging bool
	var clicks int
	var px, py float32
	return func(e ui.PointerEvent) {
		switch e.Kind {
		case ui.PointerPress:
			if e.Button != 0 {
				return
			}
			down, dragging, clicks = true, false, e.Clicks
			px, py = e.Window.X, e.Window.Y
			if m.Hooks.FloatDragBegin != nil {
				m.Hooks.FloatDragBegin()
			}
		case ui.PointerMove:
			if !down {
				return
			}
			if !dragging {
				dx, dy := e.Window.X-px, e.Window.Y-py
				if dx*dx+dy*dy < floatDragSlop*floatDragSlop {
					return
				}
				dragging = true
			}
			if m.Hooks.FloatDragMove != nil {
				m.Hooks.FloatDragMove()
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !down {
				return
			}
			moved := dragging
			down, dragging = false, false
			if e.Kind == ui.PointerRelease && !moved && onClick != nil {
				onClick(clicks)
			}
		}
	}
}

// floatMiniBtn 16x16 圆形小按钮。
func floatMiniBtn(name, tip string, active boolFn, click func()) {
	if active == nil {
		active = never
	}
	ui.ButtonBase().Label(tip).Tooltip(tip).OnClick(click).Style(
		s.Width(16), s.Height(16), s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
		s.Background(colHover), s.TextColor(colT2), s.Cursor(s.CursorPointer),
		s.When(active, s.TextColor(colAccent)),
	).Children(func() {
		ui.Icon(icon(name)).Style(s.Width(9), s.Height(9))
	})
}

// floatMenu 悬浮窗右键菜单。
func (m *Model) floatMenu(menu *ui.Menu, c *ui.Context) {
	p := m.Prefs.Get()
	menu.Submenu("形态", func(sub *ui.Menu) {
		for _, o := range []struct {
			v core.FloatingStyle
			t string
		}{{core.StyleCapsule, "胶囊"}, {core.StyleList, "迷你列表"}, {core.StyleCard, "卡片"}} {
			sub.Item(o.t).Radio(p.FloatingStyle == o.v).OnClick(func() {
				m.UpdatePrefs(func(d *core.PrefsData) { d.FloatingStyle = o.v })
			})
		}
	})
	menu.Item("穿透锁定 (⌥⌘L 解除)").Checked(p.FloatingClickThrough).OnClick(func() {
		m.UpdatePrefs(func(d *core.PrefsData) { d.FloatingClickThrough = !d.FloatingClickThrough })
	})
	menu.Item("移出后淡化").Checked(p.FloatingFade).OnClick(func() {
		m.UpdatePrefs(func(d *core.PrefsData) { d.FloatingFade = !d.FloatingFade })
	})
	menu.Separator()
	menu.Item("打开主面板").OnClick(func() {
		if m.Hooks.OpenMain != nil {
			m.Hooks.OpenMain("")
		}
	})
	menu.Item("偏好设置…").OnClick(func() {
		if m.Hooks.OpenSettings != nil {
			m.Hooks.OpenSettings("float")
		}
	})
	menu.Item("关闭悬浮窗").OnClick(func() {
		m.UpdatePrefs(func(d *core.PrefsData) { d.FloatingVisible = false })
	})
}

// floatCapsule 胶囊:单行「名称 价格 涨跌幅」。
func (m *Model) floatCapsule(st *floatState, syms *ui.Memo[[]string], cur func() string, onPointer func(ui.PointerEvent)) {
	q := ui.NewMemo(func() *ui.Signal[QuoteVM] { return m.Quote(cur()) })
	vm := func() QuoteVM { return q.Get().Get() }
	flash := ui.NewSignal(0)
	_ = flash
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.PaddingX(12), s.Gap(8), s.Align(s.Center)).
		OnPointer(onPointer).
		Tooltip(func() string {
			if n := len(syms.Get()); n > 1 {
				return fmt.Sprintf("点击切换下一只 (%d/%d)", st.cycle.Get()%n+1, n)
			}
			return ""
		}).Children(func() {
		ui.Text(func() string { return m.nameOf(cur(), vm()) }).Style(s.MaxWidth(78), s.FontSize(12), s.FontWeight(s.Medium), s.SingleLine(true))
		ui.Spacer()
		ui.Text(func() string { return vm().text(fPrice) }).Style(s.FontSize(13), s.FontWeight(s.Semibold), tnum, s.NoWrap(true),
			s.TextColor(func() s.Color { return m.colorOf(vm(), fPrice, colT1) }))
		ui.Text(func() string { return vm().text(fPct) }).Style(s.Width(58), s.TextAlign(s.End), s.FontSize(12), s.FontWeight(s.Semibold), tnum, s.NoWrap(true),
			s.TextColor(func() s.Color { return m.colorOf(vm(), fPct, colT2) }))
	})
}

// nameOf 名称:行情名称优先,其次自选名称,最后代码。
func (m *Model) nameOf(full string, vm QuoteVM) string {
	if vm.OK && vm.Q.Name != "" {
		return vm.Q.Name
	}
	return m.SymbolName(full)
}

// colorOf 按字段涨跌着色,平盘取 fallback。
func (m *Model) colorOf(vm QuoteVM, f field, fallback s.Color) s.Color {
	if t := vm.trend(f); t != data.TrendFlat {
		return m.trendColor(t)
	}
	return fallback
}

// floatCardBody 卡片:名称代码、大号现价与涨跌、走势线、最高最低。
func (m *Model) floatCardBody(st *floatState, syms *ui.Memo[[]string], cur func() string, onPointer func(ui.PointerEvent)) {
	q := ui.NewMemo(func() *ui.Signal[QuoteVM] { return m.Quote(cur()) })
	vm := func() QuoteVM { return q.Get().Get() }
	ui.Watch(cur, func(full, _ string) { m.LoadSpark(full) })
	m.LoadSpark(cur())
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.PaddingX(12), s.PaddingY(9), s.Gap(4)).
		OnPointer(onPointer).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Align(s.Baseline), s.PaddingRight(18)).Children(func() {
			ui.Text(func() string { return m.nameOf(cur(), vm()) }).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.SingleLine(true))
			ui.Text(func() string {
				if sym, ok := data.ParseSymbol(cur()); ok {
					return sym.DisplayCode()
				}
				return ""
			}).Style(s.FontSize(10), s.TextColor(colT2), tnum)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.End)).Children(func() {
			ui.Text(func() string { return vm().text(fPrice) }).Style(s.FontSize(25), s.FontWeight(s.Bold), s.LetterSpacing(-.5), s.LineHeight(1.1), tnum, s.NoWrap(true),
				s.TextColor(func() s.Color { return m.colorOf(vm(), fPrice, colT1) }))
			ui.Column().Style(s.Gap(0)).Children(func() {
				for _, f := range []field{fPct, fChg} {
					ui.Text(func() string { return vm().text(f) }).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.LineHeight(1.2), tnum, s.NoWrap(true),
						s.TextColor(func() s.Color { return m.colorOf(vm(), fPrice, colT2) }))
				}
			})
		})
		ui.DynamicOn(cur, func(full string) {
			m.sparkline(full, 40, 1.2, false, true, s.Width(s.Fill))
			ui.Row().Style(s.Width(s.Fill), s.FontSize(9.5), s.TextColor(colT2), tnum).Children(func() {
				ui.Text(func() string { return "高 " + m.Quote(full).Get().text(fHigh) })
				ui.Spacer()
				ui.Text(func() string { return "低 " + m.Quote(full).Get().text(fLow) })
			})
		})
	})
}

// floatList 迷你列表:每行名称、迷你走势、现价、涨跌幅。
// 单击展开 / 收起分时与开高低额(悬停不再自动展开);双击打开主窗口并定位到该标的,双击不改变展开状态。
func (m *Model) floatList(st *floatState, syms *ui.Memo[[]string]) {
	ui.Column().Style(s.Width(s.Fill), s.PaddingY(6)).Children(func() {
		ui.For(func() []string {
			l := syms.Get()
			if len(l) > 8 {
				l = l[:8]
			}
			return l
		}, func(full string) string { return full }, func(full string) {
			q := m.Quote(full)
			m.LoadSpark(full)
			expanded := func() bool { return st.hoverSym.Get() == full }
			// before 记录第一下点击之前的展开状态,双击的第二下据此还原,避免「展开又收起」闪一下。
			before := ""
			ui.Column().Style(s.Width(s.Fill), s.PaddingX(2), s.Cursor(s.CursorPointer)).OnPointer(m.floatPointer(func(clicks int) {
				if clicks >= 2 {
					st.hoverSym.Set(before)
					if m.Hooks.OpenMain != nil {
						m.Hooks.OpenMain(full)
					}
					return
				}
				before = st.hoverSym.Peek()
				if before == full {
					st.hoverSym.Set("")
				} else {
					st.hoverSym.Set(full)
				}
			})).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(floatListRowH), s.PaddingX(10), s.Gap(6), s.Align(s.Center), s.Radius(6),
					fadeColors, s.Hover(s.Background(colHover)), s.When(expanded, s.Background(colCard))).Children(func() {
					ui.Text(func() string { return m.nameOf(full, q.Get()) }).Style(s.Width(70), s.FontSize(12), s.FontWeight(s.Medium), s.SingleLine(true))
					m.sparkline(full, 16, 1, false, false, s.Width(38))
					ui.Spacer()
					ui.Text(m.quoteText(q, fPrice)).Style(s.Width(72), s.TextAlign(s.End), s.FontSize(12.5), s.FontWeight(s.Semibold), tnum, s.NoWrap(true),
						s.TextColor(m.quoteColorOr(q, fPrice, colT1)))
					ui.Text(m.quoteText(q, fPct)).Style(s.Width(52), s.TextAlign(s.End), s.FontSize(11.5), s.FontWeight(s.Semibold), tnum, s.NoWrap(true),
						s.TextColor(m.quoteColorOr(q, fPct, colT2)))
				})
				ui.Show(expanded, func() { m.expandedPanel(full, q, 58, 12) })
			})
		})
	})
}

// floatCategory 分类面板:默认 / 全部 / 各分组,出现在悬浮窗左侧。
func (m *Model) floatCategory(st *floatState, rows func() int, onHover func(bool)) {
	ui.Box().Style(
		s.Width(floatCatWidth), s.NoShrink(true), s.Radius(floatRadius), s.Overflow(s.Clip),
		s.Height(func() s.Length { return s.Px(float32(rows())*floatCatRowH + 12) }),
		s.Background(func() s.Color { return colFloat.Alpha(float32(m.PrefsSig.Get().FloatingOpacity)) }),
		s.BorderWidth(.5), s.BorderColor(s.LightDark(rgba(0, 0, 0, .12), rgba(255, 255, 255, .16))),
	).OnHover(onHover).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.PaddingY(6)).Children(func() {
			row := func(id, name string, count func() int) {
				sel := func() bool { return m.PrefsSig.Get().FloatingGroupID == id }
				ui.ButtonBase().Label(name).OnClick(func() {
					m.UpdatePrefs(func(p *core.PrefsData) { p.FloatingGroupID = id })
				}).Style(
					s.Width(s.Fill), s.Height(floatCatRowH), s.MarginX(4), s.PaddingX(8), s.Gap(4), s.Align(s.Center), s.Radius(6),
					fadeColors, s.Hover(s.Background(colHover)), s.When(sel, s.Background(colHover)), s.Cursor(s.CursorPointer),
				).Children(func() {
					ui.Box().Style(s.Width(10), s.NoShrink(true)).Children(func() {
						ui.Show(sel, func() { ui.Icon(icon("check")).Style(s.Width(9), s.Height(9), s.TextColor(colAccent)) })
					})
					ui.Text(name).Style(s.FontSize(12), s.SingleLine(true), s.FontWeight(func() s.Weight {
						if sel() {
							return s.Semibold
						}
						return s.Regular
					}))
					ui.Spacer()
					if count != nil {
						ui.Text(func() string { return fmt.Sprint(count()) }).Style(s.FontSize(10), s.TextColor(colT2), tnum)
					}
				})
			}
			row("", "默认", nil)
			row(FloatingCategoryAll, "全部", func() int {
				n := 0
				for _, g := range m.GroupsSig.Get() {
					n += len(g.Items)
				}
				return n
			})
			ui.For(m.GroupsSig.Get, func(g core.WatchGroup) string { return g.ID }, func(g core.WatchGroup) {
				row(g.ID, g.Name, func() int { return m.groupCount(g.ID) })
			})
		})
	})
}
