package gui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 主窗口:左侧自选侧栏 + 右侧详情 / 设置。对应 prototype 的 TD.mainWindow 与 MainView.swift。

// MainSize 主窗口默认尺寸(同 prototype 的 980x680)。
const (
	MainWidth  = 1180
	MainHeight = 720
)

// dragItem 侧栏拖拽排序时携带的自选条目 ID。
type dragItem struct{ ID string }

// mainState 主窗口的局部界面状态。
type mainState struct {
	filter     *ui.Signal[string]
	cat        *ui.Signal[string] // 用户选择的分类(可能已失效,生效值见 curCat)
	curCat     *ui.Memo[string]   // 生效的分类:失效时回落到「全部」
	sortOpen   *ui.Signal[bool]   // 排序菜单
	styleOpen  *ui.Signal[bool]   // 分类栏样式菜单
	titleOpen  *ui.Signal[bool]   // 「仅标题」样式的分类下拉
	batchOpen  *ui.Signal[bool]   // 批量添加对话框
	filterEl   ui.Element         // 过滤框,供 ⌘F 聚焦
	addOpen    *ui.Signal[bool]
	addName    *ui.Signal[string] // 添加自选的目标分组名称(下拉框的值)
	groupsOpen *ui.Signal[bool]
	renaming   *ui.Signal[string] // 正在重命名的分组 ID
	renameText *ui.Signal[string]
	delGroup   *ui.Signal[string] // 待确认删除的分组 ID
	delOpen    *ui.Signal[bool]
	dropHot    *ui.Signal[string] // 拖拽悬停的条目 / 分组 ID
	newGroup   *ui.Signal[string]
	entries    *ui.Memo[[]listEntry] // 当前列表的行(分组标题 + 标的)
}

func (m *Model) newMainState() *mainState {
	st := &mainState{
		filter:     ui.NewSignal(""),
		cat:        ui.NewSignal(m.Prefs.Get().MainCategory),
		sortOpen:   ui.NewSignal(false),
		styleOpen:  ui.NewSignal(false),
		titleOpen:  ui.NewSignal(false),
		batchOpen:  ui.NewSignal(false),
		addOpen:    ui.NewSignal(false),
		addName:    ui.NewSignal(""),
		groupsOpen: ui.NewSignal(false),
		renaming:   ui.NewSignal(""),
		renameText: ui.NewSignal(""),
		delGroup:   ui.NewSignal(""),
		delOpen:    ui.NewSignal(false),
		dropHot:    ui.NewSignal(""),
		newGroup:   ui.NewSignal(""),
	}
	st.curCat = ui.NewMemo(func() string { return m.resolveCat(st.cat.Get()) })
	st.entries = ui.NewMemoFunc(func() []listEntry {
		return m.listEntries(st.curCat.Get(), strings.TrimSpace(st.filter.Get()))
	}, entriesEqual)
	return st
}

// MainWindowView 返回主窗口的视图构造函数。
func (m *Model) MainWindowView() func() {
	return func() {
		c := ui.Current()
		m.installTheme(c)
		st := m.newMainState()
		vib := c.Vibrancy()
		active := c.WindowActive()
		es := m.effectiveStyle(c)

		// 选中项失效(被删除)或尚未选择时,自动落到第一个自选。
		ui.Watch(func() string { return m.firstSymbolIfInvalid() }, func(first, _ string) {
			if first != "" {
				m.Sel.Set(first)
			}
		})

		// 记住选中的标的:下次启动 / 打开主窗口时回到同一只。
		ui.Watch(m.Sel.Get, func(full, _ string) {
			if full != "" && m.Prefs.Get().LastSymbol != full && m.firstSymbolIfInvalid() == "" {
				m.UpdatePrefs(func(p *core.PrefsData) { p.LastSymbol = full })
			}
		})
		// 记住停留的分类。
		ui.Watch(st.curCat.Get, func(id, _ string) {
			if m.Prefs.Get().MainCategory != id {
				m.UpdatePrefs(func(p *core.PrefsData) { p.MainCategory = id })
			}
		})
		// 看板可见时,刷新协程需要把看板行情一并取回。
		ui.Watch(m.View.Get, func(v, _ string) {
			m.boardActive.Store(v == ViewBoard)
			m.Sched.Reschedule()
		})
		ui.OnCleanup(func() { m.boardActive.Store(false) })
		m.mainShortcuts(c, st)
		m.setupNav(st)

		c.Root().Style(s.Background(s.Transparent), s.TextColor(colT1))
		// 设置打开时占满整个窗口(左侧设置导航 + 右侧内容),关闭后回到三栏主界面。
		ui.Show(m.Settings.Get, func() { m.settingsWindow(c) }, func() { m.mainBody(c, st, vib, active, es) })
		m.mainDialogs(c, st)
	}
}

// mainBody 主界面:分类栏 + 列表 + 右侧主区域(看板 / 快讯 / 龙虎榜 / 标的详情)。
func (m *Model) mainBody(c *ui.Context, st *mainState, vib ui.Reader[bool], active ui.Reader[bool], es *ui.Memo[core.CatStyle]) {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.DynamicOn(es.Get, func(style core.CatStyle) {
			switch style {
			case core.CatFull:
				m.catColumn(c, st, vib, active)
				// 看板 / 快讯 / 涨跌停 / 龙虎榜没有「标的列表」,右侧整块都是内容区(两栏);
				// 只有切到分组 / 智能分类时才出现中间的列表栏(三栏)。
				ui.Show(func() bool { return !m.inMarketView() }, func() { m.listColumn(c, st, style, false, active) })
			case core.CatRail:
				m.railColumn(c, st, vib, active)
				ui.Show(func() bool { return !m.inMarketView() }, func() { m.listColumn(c, st, style, false, active) })
			default: // 分类条 / 仅标题
				m.tabsColumn(c, st, style, vib, active)
			}
		})
		// 右侧主区域:顶栏 + 滚动内容,不透明底。
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Background(colWin)).Children(func() {
			ui.Row().DragWindow().Style(
				s.Width(s.Fill), s.Height(52), s.NoShrink(true), s.Align(s.Center), s.Gap(10),
				s.PaddingX(20), s.FontSize(13), s.FontWeight(s.Semibold),
			).Children(func() {
				iconBtn("sidebar", "收起 / 展开分类栏 (⌥⌘S)", func() bool { return m.PrefsSig.Get().CatCollapsed }, m.toggleCollapse)
				m.navButtons(st)
				styleBtn := iconBtn("grid", "分类栏样式与汇总", st.styleOpen.Get, func() { st.styleOpen.Update(func(b bool) bool { return !b }) })
				ui.Popover(styleBtn, st.styleOpen, func(panel ui.Element) {
					panel.Style(s.Width(250), s.Padding(6), s.Radius(10), s.Gap(1))
					m.styleMenu()
				}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6})
				ui.Text("TrendDash")
			})
			ui.ScrollView().Style(s.Grow(1), s.Basis(0), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.PaddingX(24), s.PaddingTop(4), s.PaddingBottom(24)).Children(func() {
					ui.DynamicOn(m.View.Get, func(v string) {
						switch v {
						case ViewBoard:
							m.boardView(c)
						case ViewNews:
							m.newsView(c)
						case ViewLimit:
							m.limitView(c)
						case ViewLHB:
							m.lhbView(c)
						default:
							ui.DynamicOn(m.Sel.Get, func(full string) { m.detailView(c, full) })
						}
					})
				})
			})
		})
	})
}

// styleMenu 分类栏样式菜单:展开样式、收起后样式、汇总信息(与「设置 → 主窗口」同一份偏好)。
func (m *Model) styleMenu() {
	row := func(label, hint string, on func(core.PrefsData) bool, apply func(*core.PrefsData)) {
		menuRow(label, hint, func() bool { return on(m.PrefsSig.Get()) }, func() { m.UpdatePrefs(apply) })
	}
	menuHead("分类栏 · 展开时")
	for _, o := range []struct {
		v core.CatStyle
		t string
	}{{core.CatFull, "三栏(完整分类栏)"}, {core.CatRail, "窄轨道"}, {core.CatChips, "分类条(胶囊)"}} {
		o := o
		row(o.t, "", func(p core.PrefsData) bool { return p.CatStyle == o.v }, func(p *core.PrefsData) { p.CatStyle = o.v })
	}
	menuHead("收起后显示为")
	for _, o := range []struct {
		v core.CatStyle
		t string
	}{{core.CatRail, "窄轨道"}, {core.CatChips, "分类条(胶囊)"}, {core.CatTitle, "仅标题下拉"}} {
		o := o
		row(o.t, "", func(p core.PrefsData) bool { return p.CatCollapsedStyle == o.v }, func(p *core.PrefsData) { p.CatCollapsedStyle = o.v })
	}
	menuHead("分类汇总")
	for _, o := range []struct {
		v    core.CatSummary
		t, h string
	}{{core.CatSummaryFull, "涨跌家数 + 平均涨幅", "仅三栏有家数"}, {core.CatSummaryAvg, "仅平均涨幅", ""}, {core.CatSummaryNone, "不显示", ""}} {
		o := o
		row(o.t, o.h, func(p core.PrefsData) bool { return p.CatSummary == o.v }, func(p *core.PrefsData) { p.CatSummary = o.v })
	}
	ui.Text("更多选项见 设置 → 主窗口").Style(s.FontSize(10.5), s.TextColor(colT2), s.PaddingX(8), s.PaddingY(6))
}

// mainShortcuts 主窗口快捷键:⌘0 全部 · ⌘1–9 切换分类 · ⌘F 或 / 过滤 · ⌘N 添加 · ⇧⌘N 批量添加 · ⌥⌘S 收起分类栏 · ↑↓ 切换标的。
func (m *Model) mainShortcuts(c *ui.Context, st *mainState) {
	digits := []ui.Key{ui.Key0, ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9}
	for i, k := range digits {
		i := i
		ui.Shortcut(ui.Super, k, func() {
			defs := m.categories()
			if i < len(defs) {
				m.pickCat(st, defs[i].ID)
			}
		})
	}
	focusFilter := func() {
		if st.filterEl != (ui.Element{}) {
			st.filterEl.Focus()
		}
	}
	ui.Shortcut(ui.Super, ui.KeyF, focusFilter)
	ui.Shortcut(0, ui.KeySlash, focusFilter)
	ui.Shortcut(ui.Super, ui.KeyN, func() { m.toggleAdd(st) })
	ui.Shortcut(ui.Super|ui.Shift, ui.KeyN, func() { st.addOpen.Set(false); st.batchOpen.Set(true) })
	ui.Shortcut(ui.Super|ui.Alt, ui.KeyS, m.toggleCollapse)
	ui.Shortcut(ui.Super|ui.Shift, ui.KeyB, func() { m.openMarket(st, ViewBoard) })
	ui.Shortcut(ui.Super|ui.Shift, ui.KeyL, func() { m.openMarket(st, ViewLHB) })
	ui.Shortcut(ui.Super|ui.Shift, ui.KeyK, func() { m.openMarket(st, ViewNews) })
	step := func(d int) func() {
		return func() {
			if m.Settings.Peek() {
				return
			}
			var ids []string
			for _, e := range st.entries.Peek() {
				if !e.Header {
					ids = append(ids, e.ItemID)
				}
			}
			cur := -1
			for i, id := range ids {
				if it, _, _, ok := m.itemByID(id); ok && it.Symbol.Full() == m.Sel.Peek() {
					cur = i
				}
			}
			next := min(max(cur+d, 0), len(ids)-1)
			if next < 0 {
				return
			}
			if it, _, _, ok := m.itemByID(ids[next]); ok {
				m.pickSymbol(it.Symbol.Full())
			}
		}
	}
	ui.Shortcut(0, ui.KeyDown, step(1))
	ui.Shortcut(0, ui.KeyUp, step(-1))
}

// firstSymbolIfInvalid 选中项不可展示(未选 / 不在自选且不在最近查看)时返回第一个自选,否则返回空。
func (m *Model) firstSymbolIfInvalid() string {
	cur := m.Sel.Get()
	if m.selectionValid(cur) {
		return ""
	}
	for _, g := range m.GroupsSig.Get() {
		for _, it := range g.Items {
			return it.Symbol.Full()
		}
	}
	return ""
}

// ---------- 侧栏公共件 ----------

// sideFooter 侧栏底部栏(40pt):左侧「调节」图标的设置按钮,右侧「N 个标的 · M 个分组」。
// 旧版是悬浮在列表上的 Liquid Glass 圆钮:磨砂后发灰、盖住最后一行,图标也像太阳,所以改成固定栏。
func (m *Model) sideFooter() {
	total := ui.NewMemo(func() int {
		n := 0
		for _, g := range m.GroupsSig.Get() {
			n += len(g.Items)
		}
		return n
	})
	ui.Row().Style(
		s.Width(s.Fill), s.Height(40), s.NoShrink(true), s.PaddingX(10), s.Gap(8), s.Align(s.Center),
		s.BorderWidth(.5, 0, 0, 0), s.BorderColor(colSep),
	).Children(func() {
		m.settingsButton()
		ui.Text(func() string {
			return fmt.Sprintf("%d 个标的 · %d 个分类", total.Get(), len(m.GroupsSig.Get()))
		}).Style(s.FontSize(11), s.TextColor(colT2), tnum, s.SingleLine(true))
		ui.Spacer()
		iconBtn("refresh", "刷新全部行情", func() bool { return m.StatusSig.Get().Refreshing }, m.ForceRefresh)
	})
}

// settingsButton 「偏好设置」按钮:有新版本时带红点。
func (m *Model) settingsButton() {
	hasUpdate := func() bool { return m.Update.Get().Phase == UpdateAvailable }
	ui.Box().Style(s.Position(s.Relative)).Children(func() {
		iconBtn("sliders", "偏好设置 (⌘,)", m.Settings.Get, func() { m.Settings.Update(func(b bool) bool { return !b }) })
		ui.Show(hasUpdate, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Top(3), s.Right(3), s.Width(7), s.Height(7), s.Radius(3.5), s.Background(colDanger))
		})
	})
}

// matchKey 过滤匹配:名称 / 代码 / 拼音首字母。
func (m *Model) matchKey(key string, it core.WatchItem) bool {
	k := strings.ToLower(key)
	return strings.Contains(strings.ToLower(it.Name), k) ||
		strings.Contains(strings.ToLower(it.Symbol.DisplayCode()), k) ||
		strings.Contains(strings.ToLower(it.Symbol.Full()), k) ||
		strings.Contains(strings.ToLower(it.Pinyin), k)
}

func (m *Model) groupHeader(c *ui.Context, st *mainState, g core.WatchGroup) {
	ui.Row().Style(
		s.Width(s.Fill), s.Gap(6), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colT2),
		s.PaddingX(8), s.PaddingTop(10), s.PaddingBottom(4),
		s.When(func() bool { return st.dropHot.Get() == "g:"+g.ID }, s.Background(colAccentSoft), s.Radius(6)),
	).ContextMenu(func(menu *ui.Menu) {
		menu.Item("重命名…").OnClick(func() { st.renameText.Set(g.Name); st.renaming.Set(g.ID) })
		menu.Item("设为当前添加分组").OnClick(func() { st.addName.Set(g.Name); c.Toast("新自选将加入「" + g.Name + "」") })
		menu.Separator()
		menu.Item("删除分组").Danger().OnClick(func() { st.delGroup.Set(g.ID); st.delOpen.Set(true) })
	}).OnDragOver(func(_ dragItem, over bool) {
		if over {
			st.dropHot.Set("g:" + g.ID)
		} else if st.dropHot.Peek() == "g:"+g.ID {
			st.dropHot.Set("")
		}
	}).OnDrop(func(d dragItem, _ ui.Point) {
		st.dropHot.Set("")
		m.Watch.MoveItem(d.ID, g.ID, len(g.Items))
	}).Children(func() {
		ui.Text(g.Name).Style(s.Grow(1), s.SingleLine(true))
		ui.Text(fmt.Sprint(len(g.Items))).Style(s.FontWeight(400), s.TextColor(colT3), tnum)
	})
}

// listRow 标的列表行:名称 + 代码,右侧现价与涨跌幅;选中为强调色底白字。
// listCodeW 列表行里「代码」独立一列的宽度。
const listCodeW = 54

func (m *Model) listRow(c *ui.Context, st *mainState, itemID string, canDrag bool, active ui.Reader[bool]) {
	it, _, _, ok := m.itemByID(itemID)
	if !ok {
		return
	}
	full := it.Symbol.Full()
	q := m.Quote(full)
	selected := func() bool { return m.View.Get() == ViewList && !m.Settings.Get() && m.Sel.Get() == full }
	pinned := func() bool { return contains(m.PrefsSig.Get().Pinned, full) }
	hotID := "i:" + it.ID
	fgSel := func(base func() s.Color) func() s.Color {
		return func() s.Color {
			if selected() && active.Get() {
				return colWhite
			}
			return base()
		}
	}
	row := ui.ButtonBase().Label(it.Name).OnClick(func() { m.pickSymbol(full) }).Style(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.PaddingX(8), s.PaddingY(4), s.Radius(6), s.Position(s.Relative),
		fadeColors, s.Hover(s.Background(colHover)),
		s.When(selected, s.Background(colSel)),
		s.When(func() bool { return selected() && active.Get() }, s.Background(colAccent)),
		s.Cursor(s.CursorDefault),
	).ContextMenu(func(menu *ui.Menu) {
		m.sideItemMenu(menu, c, st, it.ID)
	}).OnDragOver(func(_ dragItem, over bool) {
		if over {
			st.dropHot.Set(hotID)
		} else if st.dropHot.Peek() == hotID {
			st.dropHot.Set("")
		}
	}).OnDrop(func(d dragItem, _ ui.Point) {
		st.dropHot.Set("")
		if _, g, idx, ok := m.itemByID(it.ID); ok {
			m.Watch.MoveItem(d.ID, g.ID, idx)
		}
	})
	if canDrag {
		row = row.DragFrom(func() any { return dragItem{ID: it.ID} })
	}
	row.Children(func() {
		// 三列:名称(+板块徽章 / 图钉 / 提醒 / 技术标签)| 代码(独立一列)| 现价与涨跌幅。
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Start), s.Gap(1)).Children(func() {
			ui.Row().Style(s.Gap(4), s.Align(s.Center), s.MaxWidth(s.Fill)).Children(func() {
				ui.Text(it.Name).Style(s.FontSize(13), s.SingleLine(true), s.TextColor(fgSel(func() s.Color { return colT1 })))
				boardChipFor(it.Symbol, true)
				ui.Show(pinned, func() {
					ui.Icon(icon("pin")).Style(s.Width(9), s.Height(9), s.Opacity(.8),
						s.TextColor(fgSel(func() s.Color { return colT2 })))
				})
				ui.Show(func() bool { return m.hasActiveAlert(full) }, func() {
					ui.Icon(icon("bell")).Style(s.Width(9), s.Height(9), s.Opacity(.9),
						s.TextColor(fgSel(func() s.Color { return colWarn })))
				})
			})
			m.listRowTag(it.Symbol)
		})
		ui.Text(it.Symbol.DisplayCode()).Style(s.Width(listCodeW), s.NoShrink(true), s.FontSize(10.5), tnum, s.SingleLine(true),
			s.TextColor(fgSel(func() s.Color { return colT2 })))
		ui.Column().Style(s.Align(s.End), s.NoShrink(true)).Children(func() {
			ui.Text(m.quoteText(q, fPrice)).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.LineHeight(1.25), tnum,
				s.TextColor(fgSel(m.quoteColorOr(q, fPrice, colT1))))
			ui.Text(m.quoteText(q, fPct)).Style(s.FontSize(10.5), s.LineHeight(1.25), tnum,
				s.TextColor(fgSel(m.quoteColorOr(q, fPrice, colT2))))
		})
		// 拖拽落点指示线:出现在该行上方。
		ui.Show(func() bool { return st.dropHot.Get() == hotID }, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Top(-1), s.Left(0), s.Width(s.Fill), s.Height(2), s.Radius(1), s.Background(colAccent))
		})
	})
}

// sideItemMenu 标的行右键菜单。
func (m *Model) sideItemMenu(menu *ui.Menu, c *ui.Context, st *mainState, itemID string) {
	it, g, idx, ok := m.itemByID(itemID)
	if !ok {
		return
	}
	full := it.Symbol.Full()
	p := m.Prefs.Get()
	pinned, floating := contains(p.Pinned, full), contains(p.FloatingSymbols, full)
	menu.Item(map[bool]string{true: "取消固定到菜单栏", false: "固定到菜单栏"}[pinned]).OnClick(func() {
		if m.TogglePinned(full) {
			c.Toast(fmt.Sprintf("已固定「%s」到菜单栏(最多 %d 只)", it.Name, core.MaxPinned))
		} else {
			c.Toast(fmt.Sprintf("已取消固定「%s」", it.Name))
		}
	})
	menu.Item(map[bool]string{true: "移出悬浮窗", false: "加入悬浮窗"}[floating]).OnClick(func() {
		if m.ToggleFloating(full) {
			c.Toast("已加入悬浮窗")
		} else {
			c.Toast("已移出悬浮窗")
		}
	})
	menu.Item("价格提醒…").OnClick(func() { m.pickSymbol(full); m.AlertFor.Set(full) })
	menu.Item("在主面板中查看").OnClick(func() { m.pickSymbol(full) })
	menu.Separator()
	manual := m.PrefsSig.Peek().SortBy == core.SortCustom && !core.IsSmartCategory(st.curCat.Peek())
	top := menu.Item("置顶").OnClick(func() { m.Watch.MoveItem(it.ID, g.ID, 0) })
	if idx <= 0 || !manual {
		top.Disabled(true)
	}
	end := menu.Item("移到末尾").OnClick(func() { m.Watch.MoveItem(it.ID, g.ID, len(g.Items)) })
	if idx >= len(g.Items)-1 || !manual {
		end.Disabled(true)
	}
	menu.Submenu("移动到分类", func(sub *ui.Menu) {
		for _, other := range m.GroupsSig.Peek() {
			if other.ID == g.ID {
				continue
			}
			o := other
			sub.Item(o.Name).OnClick(func() {
				m.Watch.MoveItem(it.ID, o.ID, len(o.Items))
				c.Toast(fmt.Sprintf("已移动到「%s」", o.Name))
			})
		}
	})
	menu.Separator()
	menu.Item("删除自选").Danger().OnClick(func() {
		m.RemoveItem(it.ID)
		c.Toast(fmt.Sprintf("已删除自选「%s」", it.Name))
	})
}

// ---------- 添加自选弹层 ----------

// addPopover 「搜索并添加自选」弹层:选分组、搜索、结果列表。
func (m *Model) addPopover(c *ui.Context, st *mainState) {
	query := ui.NewSignal("")
	sv := m.newSearchVM(query)
	names := ui.NewMemoFunc(func() []string {
		var out []string
		for _, g := range m.GroupsSig.Get() {
			out = append(out, g.Name)
		}
		return out
	}, func(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") })
	// 目标分组:名称无效时回退第一个分组。
	ui.Watch(func() string {
		list := names.Get()
		if len(list) == 0 || contains(list, st.addName.Get()) {
			return ""
		}
		return list[0]
	}, func(first, _ string) {
		if first != "" {
			st.addName.Set(first)
		}
	})
	groupID := func() string {
		for _, g := range m.GroupsSig.Get() {
			if g.Name == st.addName.Get() {
				return g.ID
			}
		}
		if gs := m.GroupsSig.Get(); len(gs) > 0 {
			return gs[0].ID
		}
		return ""
	}
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(10), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text("加入分类").Style(s.FontSize(12), s.TextColor(colT2))
			ui.Select(st.addName, names.Get).Label("加入分类").Style(s.Width(130), s.FontSize(12))
			ui.Spacer()
			textBtn("批量添加…", btnOpt{small: true, kind: btnPlain}, func() { st.addOpen.Set(false); st.batchOpen.Set(true) })
		})
		ui.Box().Style(s.Width(s.Fill), s.PaddingX(10), s.PaddingBottom(8)).Children(func() {
			f := searchField(query, "搜索 代码 / 名称 / 拼音")
			f.Style(s.Width(s.Fill)).Focus()
		})
		hairline()
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(300)).Children(func() {
			ui.Show(func() bool { return strings.TrimSpace(query.Get()) != "" }, func() {
				m.searchResults(sv, groupID, func(name, group string, added bool) {
					if added {
						c.Toast(fmt.Sprintf("已添加「%s」到「%s」", name, group))
					} else {
						c.Toast(fmt.Sprintf("「%s」已在「%s」中", name, group))
					}
				})
			}, func() {
				ui.Text("输入拼音首字母(如 GZMT)、中文名称(如 贵州茅台)或 6 位代码(如 600519),自动识别沪 / 深 / 北交所与创业板、科创板。").
					Style(s.Padding(14), s.FontSize(12), s.TextColor(colT2))
			})
		})
	})
}

// ---------- 对话框 ----------

// mainDialogs 主窗口的模态层:管理分组、重命名、删除分组确认。
func (m *Model) mainDialogs(c *ui.Context, st *mainState) {
	m.batchDialog(c, st)
	m.alertDialog(c, st)
	// 管理分组。
	ui.Dialog(st.groupsOpen, func(panel ui.Element) {
		panel.Label("管理分组")
		panel.Style(s.Width(380), s.Padding(0), s.Radius(14), s.Gap(0))
		m.groupsDialog(c, st)
	})
	// 重命名分组。
	renameOpen := ui.NewSignal(false)
	ui.Watch(st.renaming.Get, func(id, _ string) { renameOpen.Set(id != "") })
	ui.Watch(renameOpen.Get, func(on, _ bool) {
		if !on {
			st.renaming.Set("")
		}
	})
	ui.Dialog(renameOpen, func(panel ui.Element) {
		panel.Label("重命名分组")
		panel.Style(s.Width(280), s.Padding(18), s.Radius(14), s.Gap(8), s.Align(s.Stretch))
		doRename := func() {
			name := strings.TrimSpace(st.renameText.Peek())
			if name != "" {
				m.Watch.RenameGroup(st.renaming.Peek(), name)
				c.Toast("已重命名为「" + name + "」")
			}
			renameOpen.Set(false)
		}
		ui.Text("重命名分组").Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextAlign(s.Center))
		ui.Text(func() string { return "为「" + m.groupName(st.renaming.Get()) + "」输入新的名称" }).
			Style(s.FontSize(12), s.TextColor(colT2), s.TextAlign(s.Center), s.MarginBottom(6))
		ri := ui.TextInput(st.renameText).OnSubmit(doRename).Label("分组名称")
		ri.Style(s.Height(28), s.Radius(6), s.FontSize(13))
		ri.Focus()
		ui.Row().Style(s.Gap(8), s.MarginTop(8)).Children(func() {
			textBtn("取消", btnOpt{grow: true}, func() { renameOpen.Set(false) })
			textBtn("确定", btnOpt{kind: btnPrimary, grow: true}, doRename)
		})
	})
	// 删除分组确认。
	ui.AlertDialog(st.delOpen,
		func() string { return "删除分组「" + m.groupName(st.delGroup.Get()) + "」?" },
		func() string {
			return fmt.Sprintf("组内 %d 只自选将一并移除,此操作无法撤销。", m.groupCount(st.delGroup.Get()))
		},
		ui.AlertButton{Label: "取消"},
		ui.AlertButton{Label: "删除", Destructive: true, OnClick: func() {
			name := m.groupName(st.delGroup.Peek())
			m.DeleteGroup(st.delGroup.Peek())
			c.Toast("已删除分组「" + name + "」")
		}},
	)
}

func (m *Model) groupName(id string) string {
	for _, g := range m.GroupsSig.Get() {
		if g.ID == id {
			return g.Name
		}
	}
	return ""
}

func (m *Model) groupCount(id string) int {
	for _, g := range m.GroupsSig.Get() {
		if g.ID == id {
			return len(g.Items)
		}
	}
	return 0
}

// groupsDialog 管理分组:可改名、拖拽排序、删除、新建。
func (m *Model) groupsDialog(c *ui.Context, st *mainState) {
	ui.Row().Style(s.Width(s.Fill), s.PaddingX(16), s.PaddingY(14), s.Align(s.Center)).Children(func() {
		ui.Text("管理分组").Style(s.FontWeight(s.Semibold), s.FontSize(13))
		ui.Spacer()
		textBtn("完成", btnOpt{kind: btnPrimary}, func() { st.groupsOpen.Set(false) })
	})
	hairline()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(300)).Children(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.For(m.GroupsSig.Get, func(g core.WatchGroup) string { return g.ID }, func(g core.WatchGroup) {
				name := ui.NewSignal(g.Name)
				commit := func() {
					if n := strings.TrimSpace(name.Peek()); n != "" && n != g.Name {
						m.Watch.RenameGroup(g.ID, n)
					}
				}
				ui.Row().Style(
					s.Width(s.Fill), s.PaddingX(16), s.PaddingY(8), s.Gap(10), s.Align(s.Center),
					s.When(func() bool { return st.dropHot.Get() == "m:"+g.ID }, s.Background(colAccentSoft)),
				).DragFrom(func() any { return dragGroup{ID: g.ID} }).OnDragOver(func(_ dragGroup, over bool) {
					if over {
						st.dropHot.Set("m:" + g.ID)
					} else if st.dropHot.Peek() == "m:"+g.ID {
						st.dropHot.Set("")
					}
				}).OnDrop(func(d dragGroup, _ ui.Point) {
					st.dropHot.Set("")
					for i, x := range m.GroupsSig.Peek() {
						if x.ID == g.ID {
							m.Watch.MoveGroup(d.ID, i)
							break
						}
					}
				}).Children(func() {
					ui.Icon(icon("grip")).Style(s.Width(14), s.Height(14), s.TextColor(colT3))
					ui.TextInput(name).OnSubmit(commit).Label("分组名称").OnFocusLeave(commit).Style(
						s.Grow(1), s.Height(24), s.FontSize(13), s.BorderWidth(0), s.Background(s.Transparent), s.PaddingX(0))
					ui.Text(func() string { return fmt.Sprintf("%d 只", m.groupCount(g.ID)) }).Style(s.FontSize(11), s.TextColor(colT2))
					del := plainIconBtn("trash", "删除分组", 14, func() {
						st.delGroup.Set(g.ID)
						st.delOpen.Set(true)
					})
					ui.Show(func() bool { return len(m.GroupsSig.Get()) > 1 }, func() { del.Style(s.Opacity(1)) }, func() { del.Style(s.Opacity(.3)) })
				})
			})
		})
	})
	hairline()
	add := func() {
		if n := strings.TrimSpace(st.newGroup.Peek()); n != "" {
			if _, ok := m.Watch.AddGroup(n); ok {
				st.newGroup.Set("")
				c.Toast("已新建分组「" + n + "」")
			} else {
				c.Toast("分组名称已存在")
			}
		}
	}
	ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.PaddingX(16), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.TextInput(st.newGroup).Placeholder("新建分组名称").OnSubmit(add).Label("新建分组名称").Style(
			s.Grow(1), s.Height(28), s.Radius(8), s.FontSize(12.5), s.Background(colChip), s.BorderWidth(0))
		textBtn("添加", btnOpt{disabled: func() bool { return strings.TrimSpace(st.newGroup.Get()) == "" }}, add)
	})
}

// dragGroup 管理分组对话框里拖拽排序时携带的分组 ID。
type dragGroup struct{ ID string }

var _ = data.Symbol{}
