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
	MainWidth  = 980
	MainHeight = 680
	sideWidth  = 250
)

// dragItem 侧栏拖拽排序时携带的自选条目 ID。
type dragItem struct{ ID string }

// mainState 主窗口的局部界面状态。
type mainState struct {
	filter     *ui.Signal[string]
	sideHidden *ui.Signal[bool]
	addOpen    *ui.Signal[bool]
	addName    *ui.Signal[string] // 添加自选的目标分组名称(下拉框的值)
	groupsOpen *ui.Signal[bool]
	renaming   *ui.Signal[string] // 正在重命名的分组 ID
	renameText *ui.Signal[string]
	delGroup   *ui.Signal[string] // 待确认删除的分组 ID
	delOpen    *ui.Signal[bool]
	dropHot    *ui.Signal[string] // 拖拽悬停的条目 / 分组 ID
	newGroup   *ui.Signal[string]
}

func newMainState() *mainState {
	return &mainState{
		filter:     ui.NewSignal(""),
		sideHidden: ui.NewSignal(false),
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
}

// MainWindowView 返回主窗口的视图构造函数。
func (m *Model) MainWindowView() func() {
	return func() {
		c := ui.Current()
		m.installTheme(c)
		st := newMainState()
		vib := c.Vibrancy()
		bar := c.TitleBar()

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

		c.Root().Style(s.Background(s.Transparent), s.TextColor(colT1))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(func() bool { return !st.sideHidden.Get() }, func() { m.sidebar(c, st, vib) })
			// 右侧主区域:顶栏 + 滚动内容,不透明底。
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Background(colWin)).Children(func() {
				ui.Row().DragWindow().Style(
					s.Width(s.Fill), s.Height(52), s.NoShrink(true), s.Align(s.Center), s.Gap(10),
					s.PaddingRight(20), s.FontSize(13), s.FontWeight(s.Semibold),
					s.PaddingLeft(func() float32 {
						if st.sideHidden.Get() {
							return max(20, bar.Get().Left)
						}
						return 20
					}),
				).Children(func() {
					iconBtn("sidebar", "显示 / 隐藏侧栏", nil, func() { st.sideHidden.Update(func(b bool) bool { return !b }) })
					ui.Text(func() string {
						if m.Settings.Get() {
							return "偏好设置"
						}
						return "TrendDash"
					})
				})
				ui.ScrollView().Style(s.Grow(1), s.Basis(0), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.PaddingX(24), s.PaddingTop(4), s.PaddingBottom(24)).Children(func() {
						ui.Show(m.Settings.Get, func() { m.settingsView(c) }, func() {
							ui.DynamicOn(m.Sel.Get, func(full string) { m.detailView(c, full) })
						})
					})
				})
			})
		})
		m.mainDialogs(c, st)
	}
}

// firstSymbolIfInvalid 选中项不在自选里(或未选)时返回第一个自选的代码,否则返回空。
func (m *Model) firstSymbolIfInvalid() string {
	cur := m.Sel.Get()
	first := ""
	for _, g := range m.GroupsSig.Get() {
		for _, it := range g.Items {
			if first == "" {
				first = it.Symbol.Full()
			}
			if it.Symbol.Full() == cur {
				return ""
			}
		}
	}
	return first
}

// ---------- 侧栏 ----------

func (m *Model) sidebar(c *ui.Context, st *mainState, vib ui.Reader[bool]) {
	active := c.WindowActive()
	ui.Row().Style(s.Height(s.Fill), s.NoShrink(true)).Children(func() {
		ui.Column().Style(
			s.Width(sideWidth-1), s.Height(s.Fill), s.Position(s.Relative),
			s.Background(func() s.Color {
				if vib.Get() {
					return s.Transparent
				}
				return colSide
			}),
		).Children(func() {
			// 标题区:给红绿灯留位,右侧是添加 / 管理分组按钮。
			ui.Row().DragWindow().Style(s.Width(s.Fill), s.Height(52), s.NoShrink(true), s.PaddingX(14), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Spacer()
				plus := iconBtn("plus", "搜索并添加自选", st.addOpen.Get, func() { st.addOpen.Update(func(b bool) bool { return !b }) })
				ui.Popover(plus, st.addOpen, func(panel ui.Element) {
					panel.Style(s.Width(340), s.Padding(0), s.Radius(12))
					m.addPopover(c, st)
				}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6})
				iconBtn("foldergear", "管理分组", nil, func() { st.groupsOpen.Set(true) })
			})
			// 过滤框。
			ui.Row().Style(s.Width(s.Fill), s.PaddingX(10), s.PaddingBottom(6), s.NoShrink(true)).Children(func() {
				searchField(st.filter, "过滤:名称 / 代码 / 拼音").Style(s.Grow(1), s.MinWidth(0))
			})
			ui.ScrollView().Style(s.Grow(1), s.Basis(0), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.PaddingX(8), s.PaddingBottom(8)).Children(func() {
					m.sideList(c, st, active)
				})
			})
			// 底部栏:设置按钮 + 标的计数。固定在列表下方、不与列表重叠。
			m.sideFooter()
		})
		ui.Box().Style(s.Width(.5), s.Height(s.Fill), s.Background(colSep), s.NoShrink(true))
	})
}

// sideFooter 侧栏底部栏(40pt):左侧「调节」图标的设置按钮,右侧「N 个标的 · M 个分组」。
// 旧版是悬浮在列表上的 Liquid Glass 圆钮:磨砂后发灰、盖住最后一行,图标也像太阳,所以改成固定栏。
func (m *Model) sideFooter() {
	hasUpdate := func() bool { return m.Update.Get().Phase == UpdateAvailable }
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
		tip := func() string {
			if hasUpdate() {
				return "偏好设置 (⌘,) · 有新版本可更新"
			}
			return "偏好设置 (⌘,)"
		}
		ui.ButtonBase().Label("偏好设置").Tooltip(tip).OnClick(func() { m.Settings.Update(func(b bool) bool { return !b }) }).Style(
			s.Position(s.Relative), s.Width(28), s.Height(28), s.Radius(7), s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.Center), s.TextColor(colT1),
			fadeColors, s.Hover(s.Background(colHover)), s.Cursor(s.CursorPointer),
			s.When(m.Settings.Get, s.Background(colAccentSoft), s.TextColor(colAccent)),
		).Children(func() {
			ui.Icon(icon("sliders")).Style(s.Width(14), s.Height(14))
			ui.Show(hasUpdate, func() {
				ui.Box().Style(s.Position(s.Absolute), s.Top(3), s.Right(3), s.Width(7), s.Height(7), s.Radius(3.5), s.Background(colDanger))
			})
		})
		ui.Text(func() string {
			return fmt.Sprintf("%d 个标的 · %d 个分组", total.Get(), len(m.GroupsSig.Get()))
		}).Style(s.FontSize(11), s.TextColor(colT2), tnum, s.SingleLine(true))
	})
}

// sideList 分组标题 + 自选行;过滤时隐藏不匹配项并禁用拖拽。
func (m *Model) sideList(c *ui.Context, st *mainState, active ui.Reader[bool]) {
	ui.Dynamic(func() {
		key := strings.TrimSpace(st.filter.Get())
		groups := m.GroupsSig.Get()
		shown := 0
		for _, g := range groups {
			var items []int
			for i, it := range g.Items {
				if key == "" || m.matchKey(key, it) {
					items = append(items, i)
				}
			}
			if key != "" && len(items) == 0 {
				continue
			}
			shown++
			m.groupHeader(c, st, g)
			for _, i := range items {
				m.sideRow(c, st, g, i, key == "", active)
			}
		}
		if shown == 0 {
			ui.Column().Style(s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center), s.FontSize(12), s.TextColor(colT2)).Children(func() {
				ui.Text("没有匹配「" + key + "」的自选")
			})
		}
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

// sideRow 侧栏自选行:名称 + 代码,右侧现价与涨跌幅;选中为强调色底白字。
func (m *Model) sideRow(c *ui.Context, st *mainState, g core.WatchGroup, idx int, canDrag bool, active ui.Reader[bool]) {
	it := g.Items[idx]
	full := it.Symbol.Full()
	q := m.Quote(full)
	selected := func() bool { return !m.Settings.Get() && m.Sel.Get() == full }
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
	row := ui.ButtonBase().Label(it.Name).OnClick(func() {
		m.Settings.Set(false)
		m.Sel.Set(full)
	}).Style(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.PaddingX(8), s.PaddingY(4), s.Radius(6), s.Position(s.Relative),
		fadeColors, s.Hover(s.Background(colHover)),
		s.When(selected, s.Background(colSel)),
		s.When(func() bool { return selected() && active.Get() }, s.Background(colAccent)),
		s.Cursor(s.CursorDefault),
	).ContextMenu(func(menu *ui.Menu) {
		m.sideItemMenu(menu, c, st, g, idx)
	}).OnDragOver(func(_ dragItem, over bool) {
		if over {
			st.dropHot.Set(hotID)
		} else if st.dropHot.Peek() == hotID {
			st.dropHot.Set("")
		}
	}).OnDrop(func(d dragItem, _ ui.Point) {
		st.dropHot.Set("")
		m.Watch.MoveItem(d.ID, g.ID, idx)
	})
	if canDrag {
		row = row.DragFrom(func() any { return dragItem{ID: it.ID} })
	}
	row.Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Start)).Children(func() {
			ui.Row().Style(s.Gap(4), s.Align(s.Center), s.MaxWidth(s.Fill)).Children(func() {
				ui.Text(it.Name).Style(s.FontSize(13), s.SingleLine(true), s.TextColor(fgSel(func() s.Color { return colT1 })))
				ui.Show(pinned, func() {
					ui.Icon(icon("pin")).Style(s.Width(9), s.Height(9), s.Opacity(.8),
						s.TextColor(fgSel(func() s.Color { return colT2 })))
				})
			})
			ui.Text(it.Symbol.DisplayCode()).Style(s.FontSize(10.5), tnum, s.TextColor(fgSel(func() s.Color { return colT2 })))
		})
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

// sideItemMenu 自选行右键菜单。
func (m *Model) sideItemMenu(menu *ui.Menu, c *ui.Context, st *mainState, g core.WatchGroup, idx int) {
	it := g.Items[idx]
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
	menu.Item("在主面板中查看").OnClick(func() { m.Settings.Set(false); m.Sel.Set(full) })
	menu.Separator()
	top := menu.Item("置顶").OnClick(func() { m.Watch.MoveItem(it.ID, g.ID, 0) })
	if idx <= 0 {
		top.Disabled(true)
	}
	end := menu.Item("移到末尾").OnClick(func() { m.Watch.MoveItem(it.ID, g.ID, len(g.Items)) })
	if idx >= len(g.Items)-1 {
		end.Disabled(true)
	}
	menu.Submenu("移动到分组", func(sub *ui.Menu) {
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
			ui.Text("加入分组").Style(s.FontSize(12), s.TextColor(colT2))
			ui.Select(st.addName, names.Get).Label("加入分组").Style(s.Width(130), s.FontSize(12))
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
