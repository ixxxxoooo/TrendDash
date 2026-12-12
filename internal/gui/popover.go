package gui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 菜单栏 Popover:搜索、分组切换、自选列表(极简 / 带分时缩略图)、底部状态栏。
// 对应 prototype 的 TD.popoverHtml 与 PopoverView.swift。

// PopoverWidth Popover 宽度(与原型 / Swift 一致)。
const PopoverWidth = 344

// PopoverView 返回 Popover 的视图构造函数(每次打开 Popover 都会重新构造,状态随之重置)。
func (m *Model) PopoverView() func() {
	return func() {
		c := ui.Current()
		m.installTheme(c)
		query := ui.NewSignal("")
		groupID := ui.NewSignal(m.Prefs.Get().PopoverGroupID) // 记住上次停留的分组
		clickOpen := ui.NewSignal("")                         // 点击展开的行(WatchItem ID)
		sv := m.newSearchVM(query)
		vib := c.Vibrancy()

		// 当前分组:未选或已被删除时回退到第一个分组。
		curGroup := ui.NewMemo(func() string {
			gs := m.GroupsSig.Get()
			id := groupID.Get()
			for _, g := range gs {
				if g.ID == id {
					return id
				}
			}
			if len(gs) > 0 {
				return gs[0].ID
			}
			return ""
		})
		searching := ui.NewMemo(func() bool { return strings.TrimSpace(query.Get()) != "" })

		c.Root().Style(s.Background(s.Transparent))
		ui.Column().Style(
			s.Width(PopoverWidth), s.Background(func() s.Color {
				if vib.Get() {
					return s.Transparent
				}
				return colWin
			}),
			s.TextColor(colT1),
		).Children(func() {
			// 顶部工具栏:搜索框 + 打开主面板 + 悬浮窗开关。
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.PaddingX(10), s.PaddingY(8)).Children(func() {
				searchField(query, "搜索 代码 / 名称 / 拼音").Style(s.Grow(1), s.MinWidth(0))
				iconBtn("window", "打开主面板", nil, func() {
					if m.Hooks.OpenMain != nil {
						m.Hooks.OpenMain("")
					}
				})
				iconBtn("windows", "悬浮迷你窗 (⌥⌘F)", func() bool { return m.PrefsSig.Get().FloatingVisible }, func() {
					if m.Hooks.ToggleFloating != nil {
						m.Hooks.ToggleFloating()
					}
				})
			})
			hairline()

			ui.Show(searching.Get, func() {
				ui.ScrollView().Style(s.Height(m.popoverListHeight), s.Width(s.Fill)).Children(func() {
					m.searchResults(sv, curGroup.Get, func(name, group string, added bool) {
						if added {
							c.Toast(fmt.Sprintf("已添加「%s」到「%s」", name, group))
						} else {
							c.Toast(fmt.Sprintf("「%s」已在「%s」中", name, group))
						}
					})
				})
			}, func() {
				m.popoverGroupChips(groupID, curGroup, clickOpen)
				m.popoverList(c, curGroup, clickOpen)
			})

			hairline()
			m.popoverFooter()
		})
	}
}

// installTheme 为窗口装上应用主题,并让「外观」偏好(跟随系统 / 浅色 / 深色)实时生效。
func (m *Model) installTheme(c *ui.Context) {
	light, dark := appThemes()
	apply := func(a string) {
		switch a {
		case "light":
			c.SetThemes(light, light)
		case "dark":
			c.SetThemes(dark, dark)
		default:
			c.SetThemes(light, dark)
		}
	}
	ui.Watch(m.Appearance.Get, func(a, _ string) { apply(a) })
}

// searchField 搜索框:左侧放大镜,右侧清除按钮,chip 底、圆角 8、高 28。
func searchField(query *ui.Signal[string], placeholder string) ui.Element {
	return ui.SearchField(query).Placeholder(placeholder).Label(placeholder).
		Style(s.Height(28), s.Radius(8), s.FontSize(12.5), s.Background(colChip), s.BorderWidth(0),
			s.Focused(s.Background(colWin), s.BorderWidth(.5), s.BorderColor(colAccent)))
}

// popoverGroupChips 分组胶囊标签,横向可滚动。
func (m *Model) popoverGroupChips(groupID *ui.Signal[string], cur *ui.Memo[string], clickOpen *ui.Signal[string]) {
	ui.Row().Style(s.Overflow(s.ScrollX), s.Gap(6), s.PaddingX(10), s.PaddingY(6), s.Width(s.Fill), s.NoShrink(true)).Children(func() {
		ui.For(m.GroupsSig.Get, func(g core.WatchGroup) string { return g.ID }, func(g core.WatchGroup) {
			chip(g.Name, func() bool { return cur.Get() == g.ID }, func() {
				groupID.Set(g.ID)
				clickOpen.Set("")
				m.UpdatePrefs(func(p *core.PrefsData) { p.PopoverGroupID = g.ID })
			})
		})
	})
}

// popoverList 自选列表区:空分组给出提示,否则是最高 372 的滚动列表。
func (m *Model) popoverList(c *ui.Context, cur *ui.Memo[string], clickOpen *ui.Signal[string]) {
	items := ui.NewMemoFunc(func() []core.WatchItem {
		id := cur.Get()
		for _, g := range m.GroupsSig.Get() {
			if g.ID == id {
				return g.Items
			}
		}
		return nil
	}, func(a, b []core.WatchItem) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	empty := ui.NewMemo(func() bool { return len(items.Get()) == 0 })
	ui.Show(empty.Get, func() {
		// 空分组也占满同样高度,切换分类时 Popover 不会变高变矮。
		ui.Column().Style(s.Height(m.popoverListHeight), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			emptyHint("star", "该分组还没有自选,在上方搜索并点击 + 添加", "")
		})
	}, func() {
		// 列表区高度固定(不随分类、展开而变):菜单栏弹窗是原生窗口,窗口尺寸没法跟着内容做动画,
		// 内容高度一变窗口就「啪」地跳一下,所以展开只在这块固定区域里发生,多出来的部分滚动。
		ui.ScrollView().Style(s.Height(m.popoverListHeight), s.Width(s.Fill), s.PaddingY(2), s.Grow(0)).Children(func() {
			ui.For(items.Get, func(it core.WatchItem) string { return it.ID }, func(it core.WatchItem) {
				m.popoverRow(c, it, clickOpen)
			})
		})
	})
}

// popoverRow 一行自选:名称/代码、现价、涨跌幅徽章;点击展开 / 收起分时缩略图与开高低额。
// 悬停只高亮底色、不再自动展开:鼠标上下划过列表时整列不会随之伸缩抖动,展开完全由点击决定。
func (m *Model) popoverRow(c *ui.Context, it core.WatchItem, clickOpen *ui.Signal[string]) {
	full := it.Symbol.Full()
	q := m.Quote(full)
	minimal := ui.NewMemo(func() bool { return m.PrefsSig.Get().PopoverMinimal })
	pinned := ui.NewMemo(func() bool { return contains(m.PrefsSig.Get().Pinned, full) })
	expanded := ui.NewMemo(func() bool { return clickOpen.Get() == it.ID })

	ui.Watch(expanded.Get, func(on, _ bool) {
		if on {
			m.LoadSpark(full) // 展开时按需加载分时;重复调用会被去重
		}
	})

	row := ui.Column().Style(
		s.Width(s.Fill), s.PaddingX(4), s.Radius(6),
		s.When(expanded.Get, s.Background(colCard)),
		fadeColors, s.Hover(s.Background(colCard)),
	).OnClick(func() {
		if clickOpen.Peek() == it.ID {
			clickOpen.Set("")
		} else {
			clickOpen.Set(it.ID)
		}
	}).Children(func() {
		ui.Row().Style(
			s.Align(s.Center), s.Gap(8), s.PaddingX(12), s.Width(s.Fill), s.Radius(6), s.Background(m.tickFlash(q)),
			s.Height(func() s.Length {
				if minimal.Get() {
					return s.Px(30)
				}
				return s.Px(46)
			}),
		).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
					ui.Text(func() string { return displayName(q.Get(), it) }).Style(
						s.FontWeight(s.Medium), s.SingleLine(true),
						s.FontSize(func() float32 {
							if minimal.Get() {
								return 12.5
							}
							return 13
						}),
					)
					ui.Show(pinned.Get, func() {
						ui.Icon(icon("pin")).Style(s.Width(9), s.Height(9), s.TextColor(colT2))
					})
				})
				ui.Show(func() bool { return !minimal.Get() }, func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
						ui.Text(it.Symbol.DisplayCode()).Style(s.FontSize(10.5), s.TextColor(colT2), tnum)
						kindTag(it.Symbol.Kind())
					})
				})
			})
			ui.Show(func() bool { return !minimal.Get() }, func() {
				numText(m.quoteText(q, fPrice), m.quoteColorOr(q, fPrice, colT1),
					s.Width(78), s.TextAlign(s.End), s.FontSize(14), s.FontWeight(s.Semibold))
			})
			m.changeBadge(q)
		})
		ui.Show(expanded.Get, func() { m.expandedPanel(full, q, 58, 16) })
	})
	row.ContextMenu(func(menu *ui.Menu) { m.itemMenu(menu, it, c) })
}

// quoteColorOr 与 quoteColor 相同,但平盘时用 fallback(价格平盘显示主文字色)。
func (m *Model) quoteColorOr(vm interface{ Get() QuoteVM }, f field, fallback s.Color) func() s.Color {
	return func() s.Color {
		t := vm.Get().trend(f)
		if t == data.TrendFlat {
			return fallback
		}
		return m.trendColor(t)
	}
}

// displayName 展示名:行情里的名称优先,其次自选里的名称。
func displayName(vm QuoteVM, it core.WatchItem) string {
	if vm.OK && vm.Q.Name != "" {
		return vm.Q.Name
	}
	return it.Name
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// expandedPanel 展开区:分时缩略图 + 今开/最高/最低/成交额四项。
func (m *Model) expandedPanel(full string, q interface{ Get() QuoteVM }, sparkH, padX float32) {
	sp := m.Spark(full)
	ui.Column().Style(s.Width(s.Fill), s.PaddingX(padX), s.PaddingBottom(8), s.Gap(4), expandAttrs).Children(func() {
		ui.ZStack().Style(s.Width(s.Fill), s.Height(sparkH)).Children(func() {
			m.sparkline(full, sparkH, 1.2, true, true, s.Width(s.Fill))
			ui.Show(func() bool { return sp.Get().Series == nil }, func() {
				ui.Text(func() string {
					if sp.Get().Failed {
						return "分时加载失败"
					}
					return "加载中…"
				}).Style(s.FontSize(11), s.TextColor(colT3), s.AlignSelf(s.Center), s.JustifySelf(s.Center))
			})
		})
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			miniStat("今开", func() string { return q.Get().text(fOpen) })
			miniStat("最高", func() string { return q.Get().text(fHigh) })
			miniStat("最低", func() string { return q.Get().text(fLow) })
			miniStat("成交额", func() string {
				if v := q.Get(); v.OK && v.Q.Amount > 0 {
					return fmtAmount(v.Q.Amount)
				}
				return "--"
			})
		})
	})
}

func miniStat(title string, value func() string) {
	ui.Column().Style(s.Grow(1), s.Basis(0), s.Align(s.Center), s.Gap(1)).Children(func() {
		ui.Text(title).Style(s.FontSize(9), s.TextColor(colT3))
		ui.Text(value).Style(s.FontSize(10.5), s.FontWeight(s.Medium), tnum, s.NoWrap(true))
	})
}

// itemMenu 自选行右键菜单:固定到菜单栏 / 悬浮窗 / 在主面板查看 / 删除。
func (m *Model) itemMenu(menu *ui.Menu, it core.WatchItem, c *ui.Context) {
	full := it.Symbol.Full()
	p := m.Prefs.Get()
	pinned, floating := contains(p.Pinned, full), contains(p.FloatingSymbols, full)
	menu.Item(map[bool]string{true: "取消固定到菜单栏", false: "固定到菜单栏"}[pinned]).OnClick(func() {
		on := m.TogglePinned(full)
		if on {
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
	menu.Item("在主面板中查看").OnClick(func() {
		if m.Hooks.OpenMain != nil {
			m.Hooks.OpenMain(full)
		}
	})
	menu.Separator()
	menu.Item("删除自选").Danger().OnClick(func() {
		m.RemoveItem(it.ID)
		c.Toast(fmt.Sprintf("已删除自选「%s」", it.Name))
	})
}

// popoverFooter 底部状态栏:健康点、更新时间、刷新间隔、数据源、设置、退出。
func (m *Model) popoverFooter() {
	ui.Row().Style(s.Height(30), s.PaddingX(12), s.Align(s.Center), s.Gap(6), s.FontSize(10.5), s.TextColor(colT2), s.Width(s.Fill)).Children(func() {
		statusDot(func() s.Color { return m.healthColor() })
		ui.Text(func() string { return m.updatedText() }).Style(tnum, s.NoWrap(true))
		m.footerSession()
		ui.Text(func() string { return "· " + intervalText(m.StatusSig.Get().IntervalLabel) }).Style(s.NoWrap(true))
		ui.Show(func() bool { return m.StatusSig.Get().ActiveSource != "" }, func() {
			ui.Text(func() string { return "· " + m.StatusSig.Get().ActiveSource.DisplayName() }).Style(s.NoWrap(true))
		})
		ui.Spacer()
		plainIconBtn("sliders", "偏好设置", 12, func() {
			if m.Hooks.OpenSettings != nil {
				m.Hooks.OpenSettings("")
			}
		})
		textBtn("退出程序", btnOpt{kind: btnPlain, small: true}, func() {
			if m.Hooks.Quit != nil {
				m.Hooks.Quit()
			}
		}).Style(s.TextColor(colT2), s.FontSize(11))
	})
}

// healthColor 健康点颜色:绿=新鲜,橙=延迟,红=无数据,灰=已暂停。
func (m *Model) healthColor() s.Color {
	st := m.StatusSig.Get()
	if st.IntervalLabel == "已暂停" {
		return colT3
	}
	switch st.Health {
	case core.HealthStale:
		return colWarn
	case core.HealthOffline:
		return colDanger
	}
	return colSysGreen
}

// updatedText 「更新 HH:mm:ss」;尚未更新时为「尚未更新」。
func (m *Model) updatedText() string {
	st := m.StatusSig.Get()
	if st.LastUpdate.IsZero() {
		return "尚未更新"
	}
	return "更新 " + fmtClock(st.LastUpdate)
}

// intervalText 把调度标签转成界面文案:"3s" → "每 3 秒","1min" → "每 1 分钟"。
func intervalText(label string) string {
	switch {
	case strings.HasSuffix(label, "min"):
		return "每 " + strings.TrimSuffix(label, "min") + " 分钟"
	case strings.HasSuffix(label, "s"):
		return "每 " + strings.TrimSuffix(label, "s") + " 秒"
	case label == "":
		return "待命"
	}
	return label
}

// 列表区高度的取值范围与展开区预留(与 expandedPanel 的高度一致)。
const (
	popoverListMinH   = 250
	popoverListMaxH   = 420
	popoverExpandRoom = 100
)

// popoverRowHeight 一行的高度(极简模式 30,否则 46)。
func popoverRowHeight(minimal bool) float32 {
	if minimal {
		return 30
	}
	return 46
}

// PopoverListHeight 列表区的固定高度:按「标的最多的那个分组」算(行数 × 行高 + 一行展开的空间),
// 限制在 [250, 420]。所有分组共用这一个高度,所以切换分类、展开收起都不会改变窗口尺寸。
func PopoverListHeight(maxItems int, minimal bool) float32 {
	h := float32(maxItems)*popoverRowHeight(minimal) + popoverExpandRoom + 4
	return min(max(h, popoverListMinH), popoverListMaxH)
}

// popoverListHeight 响应式的列表区高度(分组增删、极简模式切换时才会变)。
func (m *Model) popoverListHeight() s.Length {
	maxItems := 0
	for _, g := range m.GroupsSig.Get() {
		maxItems = max(maxItems, len(g.Items))
	}
	return s.Px(PopoverListHeight(maxItems, m.PrefsSig.Get().PopoverMinimal))
}

// footerSession Popover 底部的简短时段标记(只在非连续竞价时显示,避免日常交易时占位)。
func (m *Model) footerSession() {
	ui.Show(func() bool {
		return m.PrefsSig.Get().SessionMark && !m.currentSession().Live()
	}, func() {
		ui.Text(func() string { return "· " + shortSession(m.currentSession().Label()) }).Style(s.NoWrap(true), s.TextColor(colWarn))
	})
}

// shortSession 去掉「下次开盘…」后缀,保证底栏不会被挤出。
func shortSession(label string) string {
	if i := strings.Index(label, " · 下次"); i >= 0 {
		return label[:i]
	}
	return label
}
