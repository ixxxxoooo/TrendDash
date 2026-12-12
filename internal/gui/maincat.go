package gui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 主窗口的分类栏与标的列表:四种呈现(三栏 / 窄轨道 / 分类条 / 仅标题下拉),
// 展开样式、收起后样式、汇总信息都来自偏好,可在「设置 → 主窗口」或工具栏样式菜单里改。
// 对应 prototype 的 TD.mainWindow(新版)。

const (
	catColW       = 220  // 三栏:分类栏宽度
	railColW      = 76   // 窄轨道宽度
	listColW      = 248  // 三栏 / 窄轨道:标的列表栏宽度
	tabsColW      = 272  // 分类条 / 仅标题:合并后的单栏宽度
	autoCollapseW = 1000 // 窗口窄于此值时,「三栏」自动按「收起后样式」显示(不改偏好)
)

// effectiveStyle 当前生效的分类栏样式:偏好的展开 / 收起样式,窗口过窄时三栏自动收起。
func (m *Model) effectiveStyle(c *ui.Context) *ui.Memo[core.CatStyle] {
	size := c.Size()
	return ui.NewMemo(func() core.CatStyle {
		p := m.PrefsSig.Get()
		es := p.EffectiveCatStyle()
		if es == core.CatFull && size.Get().Width < autoCollapseW {
			es = p.CatCollapsedStyle
		}
		return es
	})
}

// pickCat 切换分类:清空过滤词。
func (m *Model) pickCat(st *mainState, id string) {
	m.View.Set(ViewList)
	st.cat.Set(id)
	st.filter.Set("")
	st.sortOpen.Set(false)
	st.titleOpen.Set(false)
	m.Settings.Set(false)
}

// toggleCollapse 收起 / 展开分类栏。
func (m *Model) toggleCollapse() {
	m.UpdatePrefs(func(p *core.PrefsData) { p.CatCollapsed = !p.CatCollapsed })
}

func (m *Model) sideBg(vib ui.Reader[bool]) s.Attr {
	return s.Background(func() s.Color {
		if vib.Get() {
			return s.Transparent
		}
		return colSide
	})
}

// ---------- 三栏:完整分类栏 ----------

func (m *Model) catColumn(c *ui.Context, st *mainState, vib ui.Reader[bool], active ui.Reader[bool]) {
	ui.Row().Style(s.Height(s.Fill), s.NoShrink(true)).Children(func() {
		ui.Column().Style(s.Width(catColW-1), s.Height(s.Fill), s.Position(s.Relative), m.sideBg(vib)).Children(func() {
			ui.Row().DragWindow().Style(s.Width(s.Fill), s.Height(52), s.NoShrink(true), s.PaddingX(14), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Spacer()
				iconBtn("foldergear", "管理分类", nil, func() { st.groupsOpen.Set(true) })
			})
			ui.ScrollView().Style(s.Grow(1), s.Basis(0), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.PaddingX(8), s.PaddingBottom(8), s.Gap(1)).Children(func() {
					ui.Dynamic(func() {
						catHeadLabel("市场")
						for _, e := range marketEntries {
							m.catMarketRow(st, e, active)
						}
						catSep()
						for _, d := range m.categories() {
							if d.Smart {
								continue
							}
							m.catRow(c, st, d, active)
							if d.ID == core.CatAll {
								catSep()
							}
						}
						ui.ButtonBase().Label("新建分类…").OnClick(func() { st.groupsOpen.Set(true) }).Style(
							s.Width(s.Fill), s.Height(30), s.Align(s.Center), s.Gap(8), s.PaddingX(8), s.Radius(6),
							s.TextColor(colT2), s.FontSize(13), fadeColors, s.Hover(s.Background(colHover)), s.Cursor(s.CursorDefault),
						).Children(func() {
							ui.Icon(icon("plus")).Style(s.Width(15), s.Height(15), s.Opacity(.75))
							ui.Text("新建分类…")
						})
						m.smartCatBlock(c, st, active)
					})
				})
			})
			m.sideFooter()
		})
		ui.Box().Style(s.Width(.5), s.Height(s.Fill), s.Background(colSep), s.NoShrink(true))
	})
}

func catSep() {
	ui.Box().Style(s.Width(s.Fill), s.Height(.5), s.Background(colSep), s.MarginY(6), s.NoShrink(true))
}

func (m *Model) smartCatBlock(c *ui.Context, st *mainState, active ui.Reader[bool]) {
	if !m.PrefsSig.Get().SmartCats {
		return
	}
	var rank, kind []catDef
	for _, d := range m.categories() {
		if !d.Smart {
			continue
		}
		if core.IsSmartTypeCategory(d.ID) {
			kind = append(kind, d)
		} else {
			rank = append(rank, d)
		}
	}
	if len(rank) == 0 && len(kind) == 0 {
		return
	}
	catSep()
	catHeadLabel("智能分类")
	for _, d := range rank {
		m.catRow(c, st, d, active)
	}
	if len(kind) > 0 {
		ui.Box().Style(s.Width(s.Fill), s.Height(.5), s.Background(colSep), s.MarginY(4), s.NoShrink(true))
		for _, d := range kind {
			m.catRow(c, st, d, active)
		}
	}
}

// catFg 选中且窗口活跃时文字为白色,否则用 base。
func (m *Model) catFg(st *mainState, id string, active ui.Reader[bool], base func() s.Color) func() s.Color {
	return func() s.Color {
		if st.curCat.Get() == id && active.Get() {
			return colWhite
		}
		return base()
	}
}

// catRow 分类栏的一行:图标 + 名称 + 右侧汇总。
func (m *Model) catRow(c *ui.Context, st *mainState, d catDef, active ui.Reader[bool]) {
	id := d.ID
	selected := func() bool { return !m.inMarketView() && st.curCat.Get() == id }
	hotID := "c:" + id
	droppable := id != core.CatAll && !d.Smart
	row := ui.ButtonBase().Label(d.Name).OnClick(func() { m.pickCat(st, id) }).Style(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.PaddingX(8), s.PaddingY(4), s.Radius(6), s.FontSize(13),
		s.MinHeight(30), fadeColors, s.Hover(s.Background(colHover)),
		s.When(selected, s.Background(colSel)),
		s.When(func() bool { return selected() && active.Get() }, s.Background(colAccent)),
		s.When(func() bool { return st.dropHot.Get() == hotID }, s.Background(colAccentSoft)),
		s.Cursor(s.CursorDefault),
	)
	if droppable {
		g := d
		row = row.ContextMenu(func(menu *ui.Menu) { m.catMenu(menu, c, st, g.ID, g.Name) }).
			OnDragOver(func(_ dragItem, over bool) {
				if over {
					st.dropHot.Set(hotID)
				} else if st.dropHot.Peek() == hotID {
					st.dropHot.Set("")
				}
			}).OnDrop(func(it dragItem, _ ui.Point) {
			st.dropHot.Set("")
			m.moveItemToCat(c, it.ID, g.ID, g.Name)
		})
	}
	fg := m.catFg(st, id, active, func() s.Color { return colT1 })
	fg2 := m.catFg(st, id, active, func() s.Color { return colT2 })
	row.Children(func() {
		ui.Icon(icon(d.Icon)).Style(s.Width(15), s.Height(15), s.Opacity(.75), s.TextColor(fg))
		ui.Text(d.Name).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.TextColor(fg))
		m.catSummary(st, id, true, active, fg2)
	})
}

// moveItemToCat 把拖来的条目移到某分类末尾。
func (m *Model) moveItemToCat(c *ui.Context, itemID, groupID, name string) {
	it, from, _, ok := m.itemByID(itemID)
	if !ok || from.ID == groupID {
		return
	}
	n := 0
	for _, g := range m.GroupsSig.Peek() {
		if g.ID == groupID {
			n = len(g.Items)
		}
	}
	m.Watch.MoveItem(itemID, groupID, n)
	c.Toast(fmt.Sprintf("已将「%s」移到「%s」", it.Name, name))
}

// catMenu 分类的右键菜单。
func (m *Model) catMenu(menu *ui.Menu, c *ui.Context, st *mainState, id, name string) {
	menu.Item("重命名…").OnClick(func() { st.renameText.Set(name); st.renaming.Set(id) })
	menu.Item("设为当前添加分类").OnClick(func() { st.addName.Set(name); c.Toast("新自选将加入「" + name + "」") })
	menu.Separator()
	del := menu.Item("删除分类").Danger().OnClick(func() { st.delGroup.Set(id); st.delOpen.Set(true) })
	if len(m.GroupsSig.Peek()) <= 1 {
		del.Disabled(true)
	}
}

// catSummary 分类行右侧汇总:「↑N ↓N · +x.xx%」(无「均」字)。涨跌家数只在 counts 且偏好为「完整」时显示。
func (m *Model) catSummary(st *mainState, id string, counts bool, active ui.Reader[bool], fg2 func() s.Color) {
	mode := func() core.CatSummary { return m.PrefsSig.Get().CatSummary }
	sel := func() bool { return !m.inMarketView() && st.curCat.Get() == id && active.Get() }
	stat := ui.NewMemo(func() core.CatStat { return m.catStat(id) })
	tone := func(t func() data.Trend) func() s.Color {
		return func() s.Color {
			if sel() {
				return colWhite.Alpha(.92)
			}
			if fg2 != nil {
				return fg2()
			}
			return m.trendColorOr(t(), colT2)
		}
	}
	pctTone := func() s.Color {
		if sel() {
			return colWhite.Alpha(.92)
		}
		return m.trendColorOr(trendOfDiff(stat.Get().Avg, 0.005), colT2)
	}
	ui.Row().Style(s.Gap(5), s.Align(s.Center), s.NoWrap(true), s.NoShrink(true), s.FontSize(11), tnum).Children(func() {
		ui.Show(func() bool { return stat.Get().N > 0 }, func() {
			ui.DynamicOn(mode, func(md core.CatSummary) {
				if md == core.CatSummaryNone {
					ui.Text(func() string { return fmt.Sprint(stat.Get().N) }).Style(s.TextColor(func() s.Color {
						if fg2 != nil {
							return fg2()
						}
						return colT2
					}))
					return
				}
				ui.Show(func() bool { return counts && md == core.CatSummaryFull }, func() {
					ui.Text(func() string { return fmt.Sprintf("↑%d", stat.Get().Up) }).Style(s.TextColor(tone(func() data.Trend { return data.TrendUp })))
					ui.Text(func() string { return fmt.Sprintf("↓%d", stat.Get().Down) }).Style(s.TextColor(tone(func() data.Trend { return data.TrendDown })))
				})
				ui.Text(func() string { return fmtPercent(stat.Get().Avg) }).Style(s.FontWeight(s.Semibold), s.TextColor(pctTone))
			})
		})
	})
}

// catMarketRow 三栏样式的市场入口行。
func (m *Model) catMarketRow(st *mainState, e marketEntry, active ui.Reader[bool]) {
	selected := func() bool { return m.View.Get() == e.View && active.Get() }
	fg := func() s.Color {
		if selected() {
			return colWhite
		}
		return colT1
	}
	ui.ButtonBase().Label(e.Name).OnClick(func() { m.openMarket(st, e.View) }).Style(
		s.Width(s.Fill), s.Height(30), s.Align(s.Center), s.Gap(8), s.PaddingX(8), s.Radius(6), s.FontSize(13),
		fadeColors, s.Hover(s.Background(colHover)),
		s.When(selected, s.Background(colAccent)),
		s.Cursor(s.CursorDefault),
	).Children(func() {
		ui.Icon(icon(e.Icon)).Style(s.Width(15), s.Height(15), s.Opacity(.85), s.TextColor(fg))
		ui.Text(e.Name).Style(s.Grow(1), s.SingleLine(true), s.TextColor(fg))
		if e.View == ViewNews {
			ui.DynamicOn(m.NewsUnread.Get, func(n int) { nbadge(n) })
		}
	})
}

// ---------- 窄轨道 ----------

func (m *Model) railColumn(c *ui.Context, st *mainState, vib ui.Reader[bool], active ui.Reader[bool]) {
	ui.Row().Style(s.Height(s.Fill), s.NoShrink(true)).Children(func() {
		ui.Column().Style(s.Width(railColW-1), s.Height(s.Fill), s.Position(s.Relative), m.sideBg(vib)).Children(func() {
			ui.Row().DragWindow().Style(s.Width(s.Fill), s.Height(52), s.NoShrink(true))
			ui.ScrollView().Style(s.Grow(1), s.Basis(0), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(3), s.PaddingBottom(8)).Children(func() {
					ui.Dynamic(func() {
						for _, e := range marketEntries {
							m.railMarketItem(st, e, active)
						}
						ui.Box().Style(s.Width(36), s.Height(.5), s.Background(colSep), s.MarginY(3))
						for _, d := range m.categories() {
							if d.Smart {
								continue
							}
							m.railItem(c, st, d, active)
						}
						railItemBtn(st, "新建分类", func() { st.groupsOpen.Set(true) }, func() {
							ui.Icon(icon("plus")).Style(s.Width(16), s.Height(16), s.TextColor(colT2))
						}, "新建")
						m.smartRailBlock(c, st, active)
					})
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Height(40), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
				s.BorderWidth(.5, 0, 0, 0), s.BorderColor(colSep)).Children(func() { m.settingsButton() })
		})
		ui.Box().Style(s.Width(.5), s.Height(s.Fill), s.Background(colSep), s.NoShrink(true))
	})
}

// railItemBtn 轨道上的「新建」按钮(虚线框)。
func railItemBtn(_ *mainState, label string, click func(), glyph func(), name string) {
	ui.ButtonBase().Label(label).Tooltip(label).OnClick(click).Style(
		s.Width(64), s.Align(s.Center), s.Gap(2), s.PaddingY(3), s.Radius(10), s.Cursor(s.CursorDefault),
		fadeColors, s.Hover(s.Background(colHover)),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(2)).Children(func() {
			ui.Box().Style(s.Width(34), s.Height(34), s.Radius(10), s.Align(s.Center), s.Justify(s.Center),
				s.BorderWidth(1), s.BorderColor(colSep)).Children(glyph)
			ui.Text(name).Style(s.FontSize(10), s.TextColor(colT2))
		})
	})
}

func (m *Model) smartRailBlock(c *ui.Context, st *mainState, active ui.Reader[bool]) {
	if !m.PrefsSig.Get().SmartCats {
		return
	}
	var rank, kind []catDef
	for _, d := range m.categories() {
		if !d.Smart {
			continue
		}
		if core.IsSmartTypeCategory(d.ID) {
			kind = append(kind, d)
		} else {
			rank = append(rank, d)
		}
	}
	if len(rank) == 0 && len(kind) == 0 {
		return
	}
	ui.Box().Style(s.Width(36), s.Height(.5), s.Background(colSep), s.MarginY(3))
	for _, d := range rank {
		m.railItem(c, st, d, active)
	}
	if len(kind) > 0 {
		ui.Box().Style(s.Width(36), s.Height(.5), s.Background(colSep), s.MarginY(2))
		for _, d := range kind {
			m.railItem(c, st, d, active)
		}
	}
}

func (m *Model) railMarketItem(st *mainState, e marketEntry, active ui.Reader[bool]) {
	selected := func() bool { return m.View.Get() == e.View }
	ui.ButtonBase().Label(e.Name).OnClick(func() { m.openMarket(st, e.View) }).Tooltip(e.Name).Style(
		s.Width(64), s.Align(s.Center), s.Gap(1), s.PaddingY(3), s.Radius(10), s.Cursor(s.CursorDefault),
		fadeColors, s.Hover(s.Background(colHover)),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(1)).Children(func() {
			ui.Box().Style(s.Width(34), s.Height(34), s.Radius(10), s.Position(s.Relative), s.Align(s.Center), s.Justify(s.Center),
				s.Background(colCard), s.When(selected, s.Background(colAccent))).Children(func() {
				ui.Icon(icon(e.Icon)).Style(s.Width(17), s.Height(17), s.TextColor(func() s.Color {
					if selected() {
						return colWhite
					}
					return colT1
				}))
				if e.View == ViewNews {
					ui.Box().Style(s.Position(s.Absolute), s.Top(-4), s.Right(-8)).Children(func() {
						ui.DynamicOn(m.NewsUnread.Get, func(n int) { nbadge(n) })
					})
				}
			})
			ui.Text(e.Name).Style(s.FontSize(10), s.TextColor(colT2), s.SingleLine(true), s.MaxWidth(58),
				s.When(selected, s.TextColor(colT1), s.FontWeight(s.Semibold)))
		})
	})
}

func (m *Model) railItem(c *ui.Context, st *mainState, d catDef, active ui.Reader[bool]) {
	id := d.ID
	selected := func() bool { return !m.inMarketView() && st.curCat.Get() == id }
	hotID := "c:" + id
	droppable := id != core.CatAll && !d.Smart
	btn := ui.ButtonBase().Label(d.Name).OnClick(func() { m.pickCat(st, id) }).Tooltip(func() string {
		return fmt.Sprintf("%s · %d 个", d.Name, len(m.catItems(id)))
	}).Style(
		s.Width(64), s.Align(s.Center), s.Gap(1), s.PaddingY(3), s.Radius(10), s.Cursor(s.CursorDefault),
		fadeColors, s.Hover(s.Background(colHover)),
		s.When(func() bool { return st.dropHot.Get() == hotID }, s.Background(colAccentSoft)),
	)
	if droppable {
		g := d
		btn = btn.ContextMenu(func(menu *ui.Menu) { m.catMenu(menu, c, st, g.ID, g.Name) }).
			OnDragOver(func(_ dragItem, over bool) {
				if over {
					st.dropHot.Set(hotID)
				} else if st.dropHot.Peek() == hotID {
					st.dropHot.Set("")
				}
			}).OnDrop(func(it dragItem, _ ui.Point) {
			st.dropHot.Set("")
			m.moveItemToCat(c, it.ID, g.ID, g.Name)
		})
	}
	badgeFg := func() s.Color {
		if selected() {
			return colWhite
		}
		return colT1
	}
	btn.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(1)).Children(func() {
			ui.Box().Style(s.Width(34), s.Height(34), s.Radius(10), s.Position(s.Relative), s.Align(s.Center), s.Justify(s.Center),
				s.Background(colCard), s.When(selected, s.Background(colAccent))).Children(func() {
				if d.Smart || d.ID == core.CatAll {
					ui.Icon(icon(d.Icon)).Style(s.Width(17), s.Height(17), s.TextColor(badgeFg))
				} else {
					ui.Text(shortCatName(d.Name)).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(badgeFg), s.SingleLine(true))
				}
				ui.Text(func() string { return fmt.Sprint(len(m.catItems(id))) }).Style(
					s.Position(s.Absolute), s.Top(-5), s.Right(-6), s.MinWidth(16), s.Height(16), s.PaddingX(4), s.Radius(8),
					s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(colWhite), s.Background(colT3), s.TextAlign(s.Center), s.LineHeight(1.65), tnum)
			})
			ui.Text(d.Name).Style(s.FontSize(10), s.TextColor(colT2), s.SingleLine(true), s.MaxWidth(58),
				s.When(selected, s.TextColor(colT1), s.FontWeight(s.Semibold)))
			ui.Show(func() bool { return m.PrefsSig.Get().CatSummary != core.CatSummaryNone && m.catStat(id).N > 0 }, func() {
				ui.Text(func() string { return fmtPercent(m.catStat(id).Avg) }).Style(s.FontSize(9.5), tnum, s.LineHeight(1),
					s.TextColor(func() s.Color { return m.trendColorOr(trendOfDiff(m.catStat(id).Avg, 0.005), colT2) }))
			})
		})
	})
}

// ---------- 分类条 / 仅标题:单栏 ----------

func (m *Model) tabsColumn(c *ui.Context, st *mainState, style core.CatStyle, vib ui.Reader[bool], active ui.Reader[bool]) {
	ui.Row().Style(s.Height(s.Fill), s.NoShrink(true)).Children(func() {
		ui.Column().Style(s.Width(tabsColW-1), s.Height(s.Fill), s.Position(s.Relative), m.sideBg(vib)).Children(func() {
			// 顶栏左侧是系统红绿灯(约 70pt 宽),这里一律不放内容:图标行挪到下面单独一行,
			// 顶栏只在右侧放「添加 / 管理分类」,避免图标压在红绿灯上。
			ui.Row().DragWindow().Style(s.Width(s.Fill), s.Height(52), s.NoShrink(true), s.PaddingLeft(78), s.PaddingRight(14), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Spacer()
				plus := iconBtn("plus", "搜索并添加自选", st.addOpen.Get, func() { m.toggleAdd(st) })
				ui.Popover(plus, st.addOpen, func(panel ui.Element) {
					panel.Style(s.Width(340), s.Padding(0), s.Radius(12))
					m.addPopover(c, st)
				}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6})
				iconBtn("foldergear", "管理分类", nil, func() { st.groupsOpen.Set(true) })
			})
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.PaddingX(14), s.PaddingBottom(6), s.Align(s.Center)).Children(func() {
				m.marketIconStrip(st)
			})
			m.listColumn(c, st, style, true, active)
			m.sideFooter()
		})
		ui.Box().Style(s.Width(.5), s.Height(s.Fill), s.Background(colSep), s.NoShrink(true))
	})
}

// toggleAdd 打开 / 关闭「添加自选」弹层;当前分类是普通分类时默认加入它。
func (m *Model) toggleAdd(st *mainState) {
	if !st.addOpen.Peek() {
		if id := st.curCat.Peek(); id != core.CatAll && !core.IsSmartCategory(id) {
			st.addName.Set(m.catName(id))
		}
	}
	st.addOpen.Update(func(b bool) bool { return !b })
}

// ---------- 标的列表栏 ----------

// menuRow 菜单里的一行:对勾 + 文字(+ 右侧说明)。
func menuRow(label, hint string, checked boolFn, click func()) {
	ui.ButtonBase().Label(label).OnClick(click).Style(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.PaddingX(8), s.PaddingY(5), s.Radius(6), s.FontSize(12.5),
		fadeColors, s.Hover(s.Background(colHover)), s.Cursor(s.CursorDefault),
	).Children(func() {
		ui.Box().Style(s.Width(14), s.Height(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(checked, func() { ui.Icon(icon("check")).Style(s.Width(12), s.Height(12), s.TextColor(colAccent)) })
		})
		ui.Text(label).Style(s.Grow(1), s.SingleLine(true))
		if hint != "" {
			ui.Text(hint).Style(s.FontSize(10.5), s.TextColor(colT2))
		}
	})
}

func menuHead(t string) {
	ui.Text(t).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colT2), s.PaddingX(8), s.PaddingTop(6), s.PaddingBottom(2))
}

// listColumn 标的列表。embedded 为真(分类条 / 仅标题)时是合并栏的一部分,否则是独立的一栏。
func (m *Model) listColumn(c *ui.Context, st *mainState, style core.CatStyle, embedded bool, active ui.Reader[bool]) {
	showCounts := style == core.CatFull
	body := func() {
		switch {
		case style == core.CatChips:
			m.chipBar(st, active)
		case embedded: // 仅标题:标题可点开分类菜单
			m.listHead(c, st, true, showCounts, active)
		default:
			m.listHead(c, st, false, showCounts, active)
		}
		// 过滤框(分类条样式下排序按钮并入此行)。
		ui.Row().Style(s.Width(s.Fill), s.PaddingX(10), s.PaddingBottom(6), s.NoShrink(true), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(func() string {
				if style == core.CatChips {
					return "chips"
				}
				return m.catName(st.curCat.Get())
			}, func(name string) {
				ph := "在「" + name + "」中过滤(可用 #标签)"
				if style == core.CatChips {
					ph = "过滤:名称 / 代码 / 拼音 / #标签"
				}
				f := searchField(st.filter, ph)
				f.Style(s.Grow(1), s.MinWidth(0)).Ref(&st.filterEl)
			})
			if style == core.CatChips {
				m.sortAnchor(st)
			}
		})
		ui.Show(func() bool { return tagFilterHint(st.filter.Get()) != "" }, func() {
			ui.Text(func() string { return tagFilterHint(st.filter.Get()) }).Style(
				s.FontSize(10.5), s.TextColor(colT2), s.PaddingX(10), s.PaddingBottom(4), s.LineHeight(1.35))
		})
		ui.ScrollView().Style(s.Grow(1), s.Basis(0), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.PaddingX(8), s.PaddingBottom(8)).Children(func() {
				m.itemList(c, st, active)
			})
		})
	}
	if embedded {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Children(body)
		return
	}
	ui.Row().Style(s.Height(s.Fill), s.NoShrink(true)).Children(func() {
		ui.Column().Style(s.Width(listColW-1), s.Height(s.Fill), s.Background(colWin)).Children(body)
		ui.Box().Style(s.Width(.5), s.Height(s.Fill), s.Background(colSep), s.NoShrink(true))
	})
}

// sortAnchor 排序按钮 + 排序菜单。
func (m *Model) sortAnchor(st *mainState) {
	btn := iconBtn("grip", "排序", func() bool { return m.PrefsSig.Get().SortBy != core.SortCustom || st.sortOpen.Get() },
		func() { st.sortOpen.Update(func(b bool) bool { return !b }) })
	btn.Tooltip(func() string { return "排序:" + m.PrefsSig.Get().SortBy.Title() })
	ui.Popover(btn, st.sortOpen, func(panel ui.Element) {
		panel.Style(s.Width(200), s.Padding(6), s.Radius(10), s.Gap(1))
		menuHead("排序方式")
		for _, md := range core.AllSortModes {
			md := md
			menuRow(md.Title(), "", func() bool { return m.PrefsSig.Get().SortBy == md }, func() {
				m.UpdatePrefs(func(p *core.PrefsData) { p.SortBy = md })
				st.sortOpen.Set(false)
			})
		}
		ui.Text("非「自定义顺序」时不能拖拽排序;智能分类按规则固定排序").Style(s.FontSize(10.5), s.TextColor(colT2), s.PaddingX(8), s.PaddingY(6), s.LineHeight(1.4))
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
}

// listHead 列表栏标题:分类名 + 汇总;右侧排序与添加按钮。titleDd 为真时标题可点开分类菜单。
func (m *Model) listHead(c *ui.Context, st *mainState, titleDd, counts bool, active ui.Reader[bool]) {
	ui.Row().DragWindow().Style(s.Width(s.Fill), s.Height(52), s.NoShrink(true), s.PaddingLeft(14), s.PaddingRight(12), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(1)).Children(func() {
			if titleDd {
				ttl := ui.ButtonBase().Label("切换分类").OnClick(func() { st.titleOpen.Update(func(b bool) bool { return !b }) }).Style(
					s.Align(s.Center), s.AlignSelf(s.Start), s.Gap(4), s.Radius(6), s.Cursor(s.CursorPointer), s.TextColor(colT1), s.MarginLeft(-4), s.PaddingX(4),
					fadeColors, s.Hover(s.Background(colHover)),
				).Children(func() {
					ui.Text(func() string { return m.catName(st.curCat.Get()) }).Style(s.FontSize(15), s.FontWeight(s.Bold), s.SingleLine(true))
					ui.Icon(icon("chevd")).Style(s.Width(12), s.Height(12), s.TextColor(colT2))
				})
				ui.Popover(ttl, st.titleOpen, func(panel ui.Element) {
					panel.Style(s.Width(220), s.Padding(6), s.Radius(10), s.Gap(1))
					ui.Dynamic(func() {
						for _, e := range marketEntries {
							e := e
							menuRow(e.Name, "", func() bool { return m.View.Get() == e.View }, func() { m.openMarket(st, e.View) })
						}
						ui.Box().Style(s.Height(.5), s.Background(colSep), s.MarginY(4))
						for _, d := range m.categories() {
							d := d
							menuRow(d.Name, fmt.Sprint(len(m.catItems(d.ID))), func() bool { return !m.inMarketView() && st.curCat.Get() == d.ID }, func() { m.pickCat(st, d.ID) })
						}
					})
				}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
			} else {
				ui.Text(func() string { return m.catName(st.curCat.Get()) }).Style(s.FontSize(15), s.FontWeight(s.Bold), s.SingleLine(true))
			}
			ui.Row().Style(s.Gap(5), s.Align(s.Center), s.FontSize(11), s.TextColor(colT2)).Children(func() {
				ui.Text(func() string { return fmt.Sprintf("%d 个标的", len(m.catItems(st.curCat.Get()))) }).Style(tnum, s.NoWrap(true))
				ui.DynamicOn(st.curCat.Get, func(id string) {
					ui.Show(func() bool { return m.PrefsSig.Get().CatSummary != core.CatSummaryNone && m.catStat(id).N > 0 }, func() {
						ui.Text("·")
						m.catSummary(st, id, false, ui.NewSignal(false), nil)
					})
				})
			})
		})
		m.sortAnchor(st)
		if !titleDd {
			plus := iconBtn("plus", "搜索并添加自选", st.addOpen.Get, func() { m.toggleAdd(st) })
			ui.Popover(plus, st.addOpen, func(panel ui.Element) {
				panel.Style(s.Width(340), s.Padding(0), s.Radius(12))
				m.addPopover(c, st)
			}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
		}
	})
}

// chipBar 分类条:每个分类一枚胶囊(名称 + 数量 + 平均涨幅)。
func (m *Model) marketIconStrip(st *mainState) {
	ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
		for _, e := range marketEntries {
			e := e
			on := func() bool { return m.View.Get() == e.View }
			if e.View == ViewNews {
				ui.Box().Style(s.Position(s.Relative)).Children(func() {
					iconBtn(e.Icon, e.Name, on, func() { m.openMarket(st, e.View) })
					ui.Box().Style(s.Position(s.Absolute), s.Top(-2), s.Right(-4)).Children(func() {
						ui.DynamicOn(m.NewsUnread.Get, func(n int) { nbadge(n) })
					})
				})
				continue
			}
			iconBtn(e.Icon, e.Name, on, func() { m.openMarket(st, e.View) })
		}
	})
}

func (m *Model) chipBar(st *mainState, active ui.Reader[bool]) {
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(5), s.PaddingX(10), s.PaddingBottom(8), s.MaxHeight(92), s.Overflow(s.Scroll), s.NoShrink(true)).Children(func() {
		ui.Dynamic(func() {
			for _, e := range marketEntries {
				e := e
				selected := func() bool { return m.View.Get() == e.View }
				ui.ButtonBase().Label(e.Name).OnClick(func() { m.openMarket(st, e.View) }).Style(
					s.Height(24), s.PaddingX(9), s.Radius(12), s.FontSize(12), s.Align(s.Center), s.Gap(5), s.NoWrap(true),
					s.Background(colCard), s.TextColor(colT1), fadeColors, s.Hover(s.Background(colHover)), s.Cursor(s.CursorDefault),
					s.When(selected, s.Background(colAccent), s.TextColor(colWhite)),
				).Children(func() {
					ui.Icon(icon(e.Icon)).Style(s.Width(11), s.Height(11), s.Opacity(.8))
					ui.Text(e.Name)
					if e.View == ViewNews {
						ui.DynamicOn(m.NewsUnread.Get, func(n int) {
							if n > 0 {
								nbadge(n)
							}
						})
					}
				})
			}
			for _, d := range m.categories() {
				d := d
				selected := func() bool { return !m.inMarketView() && st.curCat.Get() == d.ID }
				hotID := "c:" + d.ID
				b := ui.ButtonBase().Label(d.Name).OnClick(func() { m.pickCat(st, d.ID) }).Style(
					s.Height(24), s.PaddingX(9), s.Radius(12), s.FontSize(12), s.Align(s.Center), s.Gap(5), s.NoWrap(true),
					s.Background(colCard), s.TextColor(colT1), fadeColors, s.Hover(s.Background(colHover)), s.Cursor(s.CursorDefault),
					s.When(selected, s.Background(colAccent), s.TextColor(colWhite)),
					s.When(func() bool { return st.dropHot.Get() == hotID }, s.Background(colAccentSoft)),
				)
				if d.ID != core.CatAll && !d.Smart {
					c := ui.Current()
					b = b.OnDragOver(func(_ dragItem, over bool) {
						if over {
							st.dropHot.Set(hotID)
						} else if st.dropHot.Peek() == hotID {
							st.dropHot.Set("")
						}
					}).OnDrop(func(it dragItem, _ ui.Point) {
						st.dropHot.Set("")
						m.moveItemToCat(c, it.ID, d.ID, d.Name)
					}).ContextMenu(func(menu *ui.Menu) { m.catMenu(menu, c, st, d.ID, d.Name) })
				}
				b.Children(func() {
					if d.Smart {
						ui.Icon(icon(d.Icon)).Style(s.Width(11), s.Height(11), s.Opacity(.8))
					}
					ui.Text(d.Name)
					ui.Text(func() string { return fmt.Sprint(len(m.catItems(d.ID))) }).Style(s.FontSize(10.5), tnum,
						s.TextColor(func() s.Color {
							if selected() {
								return colWhite.Alpha(.85)
							}
							return colT2
						}))
					ui.Show(func() bool { return m.PrefsSig.Get().CatSummary != core.CatSummaryNone && m.catStat(d.ID).N > 0 }, func() {
						ui.Text(func() string { return fmtPercent(m.catStat(d.ID).Avg) }).Style(s.FontSize(10), tnum,
							s.TextColor(func() s.Color {
								if selected() {
									return colWhite
								}
								return m.trendColorOr(trendOfDiff(m.catStat(d.ID).Avg, 0.005), colT2)
							}))
					})
				})
			}
		})
	})
}

// itemList 当前分类下的标的行;空状态给出下一步。
func (m *Model) itemList(c *ui.Context, st *mainState, active ui.Reader[bool]) {
	entries := st.entries
	canDrag := ui.NewMemo(func() bool {
		return strings.TrimSpace(st.filter.Get()) == "" && m.PrefsSig.Get().SortBy == core.SortCustom && !core.IsSmartCategory(st.curCat.Get())
	})
	ui.Dynamic(func() {
		es := entries.Get()
		m.prefetchListTags(es)
		drag := canDrag.Get()
		cat := st.curCat.Get()
		key := strings.TrimSpace(st.filter.Get())
		if len(es) == 0 {
			m.emptyList(st, cat, key)
			return
		}
		for _, e := range es {
			if e.Header {
				for _, g := range m.GroupsSig.Peek() {
					if g.ID == e.GroupID {
						m.groupHeader(c, st, g)
					}
				}
				continue
			}
			m.listRow(c, st, e.ItemID, drag, active)
		}
	})
}

func (m *Model) emptyList(st *mainState, cat, key string) {
	ui.Column().Style(s.Width(s.Fill), s.PaddingY(36), s.PaddingX(12), s.Align(s.Center), s.Gap(10), s.FontSize(12), s.TextColor(colT2)).Children(func() {
		switch {
		case key != "":
			ui.Text("「"+m.catName(cat)+"」里没有匹配「"+key+"」的标的").Style(s.TextAlign(s.Center), s.LineHeight(1.45))
			if cat != core.CatAll {
				if n := m.matchOutside(key); n > 0 {
					textBtn(fmt.Sprintf("在「全部」中查看 %d 个结果", n), btnOpt{small: true}, func() {
						st.cat.Set(core.CatAll)
					})
				}
			}
		case cat == core.CatSmartPinned:
			ui.Text("还没有固定的标的\n在标的详情点图钉即可固定").Style(s.TextAlign(s.Center), s.LineHeight(1.5))
		case core.IsSmartCategory(cat):
			ui.Text("暂无内容").Style(s.TextAlign(s.Center))
		default:
			ui.Text("这个分类还是空的").Style(s.TextAlign(s.Center))
			textBtn("添加标的", btnOpt{small: true, kind: btnPrimary}, func() { m.toggleAdd(st) })
		}
	})
}
