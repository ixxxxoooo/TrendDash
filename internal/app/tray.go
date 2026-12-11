package app

import (
	"log"

	"github.com/egoist/mygo"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// trayStamp 记录上次写入托盘的文字内容,没变化就不重复调用系统接口。
type trayStamp struct {
	title, tip string
}

// iconStamp 记录上次设置的图标参数。
type iconStamp struct {
	empty, has, redUp, stealth, dark bool
	trend                            data.Trend
	set                              bool
}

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

	a.trayMu.Lock()
	icon := iconStamp{empty: info.Empty, has: info.HasQuote, redUp: info.RedUp, stealth: info.Stealth, dark: dark, trend: info.Trend, set: true}
	setIcon := icon != a.lastIcon
	if setIcon {
		a.lastIcon = icon
	}
	text := trayStamp{title: info.Title, tip: info.ToolTip}
	setText := text != a.lastTray
	if setText {
		a.lastTray = text
	}
	a.trayMu.Unlock()

	if setIcon {
		png, tmpl := trendIcon(info.Empty, info.Trend, info.HasQuote, info.RedUp, info.Stealth, dark)
		if err := t.SetIcon(png, tmpl); err != nil {
			log.Println("设置菜单栏图标失败:", err)
		}
	}
	if setText {
		t.SetTitle(info.Title)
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
