package app

import (
	"log"

	"github.com/egoist/mygo"

	"github.com/ixxxxoooo/TrendDash/internal/brand"
	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// trayStamp 记录上次写入托盘的文字内容,没变化就不重复调用系统接口。
type trayStamp struct {
	title, tip string
}

// iconStamp 记录上次设置的图标参数。
type iconStamp struct {
	kind                 int
	redUp, stealth, dark bool
	set                  bool
	// text / minW 文字位图的内容与最小宽度(仅文字模式)。
	text string
	minW int
}

// kindBitmap 文字模式:托盘图标是按涨跌着色的文字位图(brand.RenderText)。
const kindBitmap = -1

// createTray 创建菜单栏常驻项并绑定点击:左键切换 Popover,右键弹菜单。
func (a *App) createTray() error {
	t, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "main",
		ToolTip: appName,
	})
	if err != nil {
		return err
	}
	a.tray = t
	a.dark.Store(t.Dark())
	t.OnClick(a.togglePopover)
	t.OnRightClick(a.showTrayMenu)
	t.OnAppearanceChange(func() {
		a.dark.Store(t.Dark())
		a.updateTray()
	})
	return nil
}

// updateTray 按偏好与最新行情刷新菜单栏图标、标题与悬停提示(可在任意 goroutine 调用)。
func (a *App) updateTray() {
	t := a.tray
	if t == nil || a.m == nil {
		return
	}
	info := a.m.Tray(int(a.rotate.Load()))
	dark := a.dark.Load()

	// 文字模式:标题要按涨跌着色,而系统托盘标题是不能局部着色的纯文本,
	// 所以把文字画成非模板位图当图标,标题置空。系统字体缺失时回退为纯文本标题。
	bitmap := len(info.Segs) > 0 && brand.FontsAvailable()

	a.trayMu.Lock()
	var icon iconStamp
	if bitmap {
		icon = iconStamp{kind: kindBitmap, set: true, text: brand.SegsKey(info.Segs), minW: info.MinWidth,
			redUp: info.RedUp, stealth: info.Stealth, dark: dark}
	} else {
		kind := brand.Kind(info.Title != "", info.Tint, info.HasQuote, info.Trend)
		icon = iconStamp{kind: kind, set: true}
		if kind != brand.KindTemplate && kind != brand.KindBlank {
			icon.redUp, icon.stealth, icon.dark = info.RedUp, info.Stealth, dark
		}
	}
	setIcon := icon != a.lastIcon
	if setIcon {
		a.lastIcon = icon
	}
	title := info.Title
	if bitmap {
		title = ""
	}
	text := trayStamp{title: title, tip: info.ToolTip}
	setText := text != a.lastTray
	if setText {
		a.lastTray = text
	}
	a.trayMu.Unlock()

	if setIcon {
		var (
			png  []byte
			tmpl bool
		)
		if bitmap {
			png = brand.RenderText(info.Segs, brand.TextStyle{RedUp: info.RedUp, Stealth: info.Stealth, Dark: dark, MinWidth: info.MinWidth})
		} else {
			png, tmpl = brand.Glyph(icon.kind, info.RedUp, info.Stealth, dark)
		}
		if err := t.SetIcon(png, tmpl); err != nil {
			log.Println("设置菜单栏图标失败:", err)
		}
	}
	if setText {
		t.SetTitle(title)
		tip := appName
		if info.ToolTip != "" {
			tip += "\n" + info.ToolTip
		}
		t.SetToolTip(tip)
	}
}

// showTrayMenu 右键菜单;菜单只在弹出期间设置,左键仍然用来开关 Popover。
func (a *App) showTrayMenu() {
	a.closePopover()
	floatTitle := "显示悬浮窗"
	if a.m.Prefs.Get().FloatingVisible {
		floatTitle = "隐藏悬浮窗"
	}
	click := func(f func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { f() }
	}
	items := []*mygo.MenuItem{
		{Label: "打开主面板", Click: click(func() { a.showMain("", false, "") })},
		{Label: "菜单栏显示", Submenu: a.trayDisplayMenu(click)},
		{Label: floatTitle, Accelerator: "Alt+Cmd+F", Click: click(a.toggleFloating)},
		{Label: "立即刷新", Click: click(func() { a.m.Sched.RefreshOnDemand() })},
		{Label: "偏好设置…", Accelerator: "CmdOrCtrl+,", Click: click(func() { a.showMain("", true, "") })},
		{Label: a.upd.menuTitle(), Click: click(func() { a.upd.menuAction(a) })},
		mygo.Separator(),
		{Role: mygo.RoleQuit, Label: "退出 " + appName},
	}
	a.tray.SetMenu(mygo.NewMenu(items))
	defer a.tray.SetMenu(nil)
	a.tray.PopUpMenu()
}

// toggleFloating 显示/隐藏悬浮窗(主线程);同时解除老板键隐藏状态。
func (a *App) toggleFloating() {
	a.closePopover()
	a.boss = false
	a.m.UpdatePrefs(func(p *corePrefs) { p.FloatingVisible = !p.FloatingVisible })
	a.applyFloating()
}

// trayDisplayMenu 「菜单栏显示」子菜单:快速切换仅图标 / 轮播 / 指定某一只(✓ 标记当前)。
func (a *App) trayDisplayMenu(click func(func()) func(*mygo.MenuItem, *mygo.Window)) []*mygo.MenuItem {
	p := a.m.Prefs.Get()
	set := func(content core.TrayContent, symbol string) func(*mygo.MenuItem, *mygo.Window) {
		return click(func() {
			a.m.UpdatePrefs(func(d *corePrefs) {
				d.TrayContent = content
				if symbol != "" {
					d.TraySymbol = symbol
				}
			})
		})
	}
	items := []*mygo.MenuItem{
		{Label: "仅图标", Type: mygo.MenuItemCheckbox, Checked: p.TrayContent == core.TrayContentIcon, Click: set(core.TrayContentIcon, "")},
		{Label: "轮播", Type: mygo.MenuItemCheckbox, Checked: p.TrayContent == core.TrayContentRotate, Disabled: len(p.Pinned) < 2, Click: set(core.TrayContentRotate, "")},
	}
	if len(p.Pinned) > 0 {
		items = append(items, mygo.Separator())
	}
	for _, full := range p.Pinned {
		if _, ok := data.ParseSymbol(full); !ok {
			continue
		}
		items = append(items, &mygo.MenuItem{
			Label:   a.m.SymbolName(full),
			Type:    mygo.MenuItemCheckbox,
			Checked: p.TrayContent == core.TrayContentSymbol && p.TraySymbol == full,
			Click:   set(core.TrayContentSymbol, full),
		})
	}
	return items
}
