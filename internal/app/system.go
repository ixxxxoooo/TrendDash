package app

import (
	"errors"
	"log"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo"

	"github.com/ixxxxoooo/TrendDash/internal/gui"
)

// power 把系统睡眠 / 锁屏映射为核心层的电源状态:暂停或降频时不请求行情。
type power struct {
	asleep, locked atomic.Bool
}

// Suspended 系统睡眠或屏幕锁定时暂停刷新。
func (p *power) Suspended() bool { return p.asleep.Load() || p.locked.Load() }

// Conserving 低电量模式下刷新间隔翻倍。
func (p *power) Conserving() bool { return mygo.Power.Battery().LowPower }

// installPower 订阅睡眠 / 唤醒 / 锁屏 / 解锁事件;唤醒与解锁后立刻补一次行情。
func (a *App) installPower() {
	resume := func() {
		a.m.Sched.RefreshOnDemand()
		a.m.Sched.Reschedule()
	}
	mygo.Power.OnSuspend(func() { a.pw.asleep.Store(true) })
	mygo.Power.OnResume(func() { a.pw.asleep.Store(false); resume() })
	mygo.Power.OnLockScreen(func() { a.pw.locked.Store(true) })
	mygo.Power.OnUnlockScreen(func() { a.pw.locked.Store(false); resume() })
}

// registerShortcuts 注册全局快捷键:
// ⌥⌘F 悬浮窗显隐,⌥⌘L 悬浮窗点击穿透,⌥⌘H 老板键,⌥⌘M 摸鱼模式。
func (a *App) registerShortcuts() {
	reg := func(acc string, fn func()) {
		if err := mygo.GlobalShortcut.Register(acc, func() { a.onMain(fn) }); err != nil {
			log.Printf("注册全局快捷键 %s 失败: %v", acc, err)
		}
	}
	reg("Alt+Cmd+F", a.toggleFloating)
	reg("Alt+Cmd+L", func() {
		a.m.UpdatePrefs(func(p *corePrefs) { p.FloatingClickThrough = !p.FloatingClickThrough })
		a.applyFloating()
	})
	reg("Alt+Cmd+H", a.toggleBossKey)
	reg("Alt+Cmd+M", func() { a.m.UpdatePrefs(func(p *corePrefs) { p.Stealth = !p.Stealth }) })
}

// appMenu 应用主菜单:提供 ⌘, ⌘W ⌘Q 与文本编辑快捷键(搜索框里的 ⌘C/⌘V/⌘A 依赖它)。
func (a *App) appMenu() *mygo.Menu {
	click := func(f func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { f() }
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: appName, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout, Label: "关于 " + appName},
			mygo.Separator(),
			{Label: "偏好设置…", Accelerator: "CmdOrCtrl+,", Click: click(func() { a.showMain("", true, "") })},
			{Label: "检查更新…", Click: click(func() { a.upd.menuAction(a) })},
			mygo.Separator(),
			{Role: mygo.RoleHide, Label: "隐藏 " + appName},
			{Role: mygo.RoleHideOthers},
			mygo.Separator(),
			{Role: mygo.RoleQuit, Label: "退出 " + appName},
		}},
		{Role: mygo.RoleFileMenu}, // 关闭窗口(⌘W)
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleWindowMenu},
	})
}

// syncLaunchAtLogin 启动时以系统实际状态为准校正「开机自启」偏好。
func (a *App) syncLaunchAtLogin() {
	actual := mygo.App.OpenAtLogin()
	if a.m.Prefs.Get().LaunchAtLogin != actual {
		a.m.UpdatePrefs(func(p *corePrefs) { p.LaunchAtLogin = actual })
	}
}

// wireHooks 把界面层的动作回调接到应用控制器。所有回调都在界面(主)线程触发。
func (a *App) wireHooks() {
	a.m.Hooks = gui.Hooks{
		OpenMain:         func(sym string) { a.showMain(sym, false, "") },
		OpenSettings:     func(section string) { a.showMain("", true, section) },
		ToggleFloating:   a.toggleFloating,
		ClosePopover:     a.closePopover,
		Quit:             mygo.App.Quit,
		CheckUpdate:      func() { a.upd.check(a, true) },
		InstallUpdate:    func() { a.upd.install(a) },
		SkipUpdate:       func() { a.upd.skip(a) },
		OpenURL:          func(u string) { go func() { _ = mygo.Shell.OpenExternal(u) }() },
		RevealInFinder:   func(path string) { mygo.Shell.ShowItemInFolder(path) },
		SetLaunchAtLogin: mygo.App.SetOpenAtLogin,
		ApplyFloating:    a.applyFloating,
		ResizeFloating:   a.resizeFloating,
		FloatDragBegin:   a.floatDragBegin,
		FloatDragMove:    a.floatDragMove,
		PickSavePath:     a.pickSavePath,
		PickOpenPath:     a.pickOpenPath,
		OpenNews: func() {
			a.showMain("", false, "")
			a.post(func() { a.m.OpenNewsView() })
		},
		Notify: a.notify,
	}
	// 点击系统通知:打开主窗口并定位到提醒所属的标的。
	mygo.App.OnNotificationClick(func(id string) {
		a.onMain(func() { a.openFromNotification(id) })
	})
}

// notify 发一条 macOS 系统通知。权限未授权时 Show 会返回 ErrNotificationsDenied,由界面提示用户去系统设置开启。
func (a *App) notify(n gui.Notice) error {
	if !mygo.NotificationsSupported() {
		return errNotificationsUnsupported
	}
	return mygo.NewNotification(mygo.NotificationOptions{
		ID: n.ID, Title: n.Title, Body: n.Body, Silent: n.Silent, Group: "price-alerts",
	}).Show()
}

// openFromNotification 通知 ID 形如 alert:<规则ID>;找到规则所属标的后打开主窗口。
func (a *App) openFromNotification(id string) {
	if strings.HasPrefix(id, "news:") {
		a.showMain("", false, "")
		a.post(func() { a.m.OpenNewsView() })
		return
	}
	ruleID := strings.TrimPrefix(id, "alert:")
	for _, r := range a.m.Alerts.Rules() {
		if r.ID == ruleID {
			a.showMain(r.Symbol, false, "")
			return
		}
	}
	a.showMain("", false, "")
}

var errNotificationsUnsupported = errors.New("此系统不支持通知")

// pickSavePath 弹出系统存储面板(在后台 goroutine 里阻塞等待,结果切回界面线程)。
func (a *App) pickSavePath(suggested string, done func(path string, ok bool)) {
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:             "导出备份",
			DefaultPath:       suggested,
			ButtonLabel:       "导出",
			Filters:           []mygo.FileFilter{{Name: "TrendDash 备份", Extensions: []string{"json"}}},
			CreateDirectories: true,
		})
		a.post(func() { done(path, err == nil && path != "") })
	}()
}

// pickOpenPath 弹出系统打开面板选择备份文件。
func (a *App) pickOpenPath(done func(path string, ok bool)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       "导入备份",
			ButtonLabel: "导入",
			Filters:     []mygo.FileFilter{{Name: "TrendDash 备份", Extensions: []string{"json"}}},
		})
		a.post(func() {
			if err != nil || len(paths) == 0 {
				done("", false)
				return
			}
			done(paths[0], true)
		})
	}()
}
