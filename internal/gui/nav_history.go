package gui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 主窗口的前进 / 后退:看板、快讯、涨跌停、龙虎榜、各标的、各分类、设置页共用一套访问历史。
// 历史只在 UI 线程读写,不需要加锁。

const navMax = 60

// navEntry 一条访问记录。key 相同视为同一页(不重复入栈)。
type navEntry struct {
	key      string
	view     string
	sel      string
	cat      string
	settings bool
}

type navHistory struct {
	stack   []navEntry
	idx     int
	canBack *ui.Signal[bool]
	canFwd  *ui.Signal[bool]
}

func newNavHistory() *navHistory {
	return &navHistory{idx: -1, canBack: ui.NewSignal(false), canFwd: ui.NewSignal(false)}
}

// navKeyOf 当前页面的稳定标识:设置页 / 市场视图只看视图本身,标的详情还要看选中标的与分类。
func navKeyOf(settings bool, view, sel, cat string) string {
	switch {
	case settings:
		return "settings"
	case view != ViewList:
		return view
	default:
		return fmt.Sprintf("list|%s|%s", sel, cat)
	}
}

// record 当前页面变了就入栈(丢掉「前进」分支);与栈顶相同则只更新栈顶快照。
func (h *navHistory) record(e navEntry) {
	if h.idx >= 0 && h.idx < len(h.stack) && h.stack[h.idx].key == e.key {
		h.stack[h.idx] = e
		return
	}
	h.stack = append(h.stack[:h.idx+1], e)
	if len(h.stack) > navMax {
		h.stack = h.stack[len(h.stack)-navMax:]
	}
	h.idx = len(h.stack) - 1
	h.sync()
}

func (h *navHistory) sync() {
	h.canBack.Set(h.idx > 0)
	h.canFwd.Set(h.idx >= 0 && h.idx < len(h.stack)-1)
}

// step 移动 d 格(-1 后退 / +1 前进),返回要恢复的记录。
func (h *navHistory) step(d int) (navEntry, bool) {
	j := h.idx + d
	if j < 0 || j >= len(h.stack) {
		return navEntry{}, false
	}
	h.idx = j
	h.sync()
	return h.stack[j], true
}

// setupNav 建立历史记录与快捷键(⌘[ 后退 / ⌘] 前进)。主窗口创建时调用一次。
func (m *Model) setupNav(st *mainState) {
	h := newNavHistory()
	m.nav = h
	key := ui.NewMemo(func() string {
		return navKeyOf(m.Settings.Get(), m.View.Get(), m.Sel.Get(), st.curCat.Get())
	})
	ui.Watch(key.Get, func(_, _ string) {
		h.record(navEntry{
			key:      navKeyOf(m.Settings.Peek(), m.View.Peek(), m.Sel.Peek(), st.curCat.Peek()),
			view:     m.View.Peek(),
			sel:      m.Sel.Peek(),
			cat:      st.curCat.Peek(),
			settings: m.Settings.Peek(),
		})
	})
	ui.Shortcut(ui.Super, ui.KeyBracketLeft, func() { m.navMove(st, -1) })
	ui.Shortcut(ui.Super, ui.KeyBracketRight, func() { m.navMove(st, 1) })
}

// navMove 后退 / 前进一步,把窗口恢复成那一条记录的样子。
func (m *Model) navMove(st *mainState, d int) {
	if m.nav == nil {
		return
	}
	e, ok := m.nav.step(d)
	if !ok {
		return
	}
	st.filter.Set("")
	st.sortOpen.Set(false)
	st.titleOpen.Set(false)
	m.Settings.Set(e.settings)
	if e.settings {
		return
	}
	m.View.Set(e.view)
	if e.view == ViewList {
		st.cat.Set(e.cat)
		m.Sel.Set(e.sel)
	} else if e.view == ViewNews && m.svc != nil && m.svc.News != nil {
		m.svc.News.MarkAllRead()
		m.syncNewsUnread()
	}
}

// navButtons 顶栏的「后退 / 前进」图标按钮。
func (m *Model) navButtons(st *mainState) {
	navBtn("chevl", "后退 (⌘[)", m.nav.canBack.Get, func() { m.navMove(st, -1) })
	navBtn("chevr", "前进 (⌘])", m.nav.canFwd.Get, func() { m.navMove(st, 1) })
}

// navBtn 带可用状态的图标按钮:不可用时变淡且点击无效。
func navBtn(name, tip string, enabled boolFn, click func()) ui.Element {
	return ui.ButtonBase().Label(tip).Tooltip(tip).OnClick(func() {
		if enabled() {
			click()
		}
	}).Style(
		s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(colT1), fadeColors, s.Hover(s.Background(colHover)),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.Opacity(func() float32 {
			if enabled() {
				return 1
			}
			return .32
		}),
	).Children(func() {
		ui.Icon(icon(name)).Style(s.Width(15), s.Height(15))
	})
}
