// Package app 是 TrendDash 的应用控制器:把界面层(internal/gui)接到 MyGO 的
// 托盘、窗口、全局快捷键、电源事件与自动更新上。
//
// 线程约定:
//   - 窗口、托盘菜单、Flyout 的创建与销毁只在主线程(MyGO 回调都在主线程)。
//   - 核心层(行情、偏好)的订阅回调可能来自任意 goroutine,通过 onMain / post 切回主线程。
//   - 界面信号只在界面线程读写,统一经 post 进入(见 post 的说明)。
package app

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/gui"
)

// 环境变量(测试 / 截图 / 脚本用)。
const (
	// EnvDataDir 覆盖数据目录。
	EnvDataDir = "TRENDDASH_DATA_DIR"
	// EnvDemo 设为 1 时使用内置演示数据源,不访问网络。
	EnvDemo = "TRENDDASH_DEMO"
)

// appName 应用名;窗口标题、菜单、数据目录都用它。
const appName = "TrendDash"

// App 是应用控制器。
type App struct {
	args    []string
	version string
	dir     string

	m *gui.Model

	// 以下字段只在主线程读写。
	tray           *mygo.Tray
	pop            *mygo.Window
	main           *mygo.Window
	float          *mygo.Window
	boss           bool // 老板键隐藏中
	bossMain       bool // 老板键触发前主窗口是否打开
	floatW, floatH float32
	floatSave      *time.Timer
	dragCursor     mygo.Point // 悬浮窗按住拖动:按下时的鼠标屏幕位置
	dragWin        mygo.Point // 悬浮窗按住拖动:按下时的窗口位置

	// 跨线程可见的窗口登记表,供 post 选择承载界面更新的窗口。
	winMu sync.Mutex
	wins  []*mygo.Window

	pw   *power
	dark atomic.Bool
	// appearanceSrc 上次下发给系统的外观来源,没变化就不重复设置。
	appearanceMu  sync.Mutex
	appearanceSrc string
	rotate        atomic.Int32

	trayMu   sync.Mutex
	lastTray trayStamp
	lastIcon iconStamp

	upd updater

	stop chan struct{}

	// selfOut 非空表示自检模式,报告写到该路径。
	selfOut string
}

// New 创建应用控制器。args 为命令行参数(不含程序名)。
func New(args []string) *App {
	return &App{args: args, pw: &power{}, stop: make(chan struct{})}
}

// dataDir 数据目录:环境变量优先,否则 ~/Library/Application Support/TrendDash。
func dataDir() string {
	if d := os.Getenv(EnvDataDir); d != "" {
		return d
	}
	if d, err := mygo.App.Path(mygo.PathUserData); err == nil && d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Application Support", appName)
}

// Run 完成初始化并进入事件循环。
func (a *App) Run() error {
	mygo.App.SetName(appName)
	a.version = mygo.App.Version()
	if a.version == "" {
		a.version = "dev"
	}
	// 无界面的备份命令行与自检模式不占用单实例锁。
	headless := hasBackupArgs(a.args)
	selfMode, selfOut := selfTestArgs(a.args)
	a.selfOut = selfOut
	if !headless && selfMode == "" && !mygo.App.RequestSingleInstanceLock() {
		return nil // 已有实例在运行:激活由它处理,本进程退出
	}
	a.dir = dataDir()
	if err := os.MkdirAll(a.dir, 0o700); err != nil {
		return err
	}

	mygo.App.OnSecondInstance(func([]string, string) { a.onMain(func() { a.showMain("", false, "") }) })
	mygo.App.WhenReady(func() {
		if err := a.start(headless); err != nil {
			log.Fatal("启动失败: ", err)
		}
	})
	return mygo.App.Run()
}

// hasBackupArgs 是否带有备份命令行参数。
func hasBackupArgs(args []string) bool {
	for _, x := range args {
		if strings.HasPrefix(x, "--import-backup=") || strings.HasPrefix(x, "--export-backup=") {
			return true
		}
	}
	return false
}

// newModel 创建界面状态:默认走真实数据源,TRENDDASH_DEMO=1 走演示数据。
func (a *App) newModel() (*gui.Model, error) {
	var router data.Router
	if os.Getenv(EnvDemo) == "1" {
		router = data.NewDemoRouter()
	} else {
		router = data.NewDefaultRouter()
	}
	return gui.NewModel(gui.Env{Dir: a.dir, Router: router, Power: a.pw, Post: a.post, Version: a.version})
}

// start 在应用就绪后装配全部组件。
func (a *App) start(headless bool) error {
	m, err := a.newModel()
	if err != nil {
		return err
	}
	a.m = m
	if headless {
		_, lines := m.HandleBackupArgs(a.args)
		for _, l := range lines {
			os.Stdout.WriteString(l + "\n")
		}
		mygo.App.Exit(0)
		return nil
	}

	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {}) // 窗口全关后继续常驻菜单栏
	mygo.App.SetMenu(a.appMenu())
	a.wireHooks()

	if err := a.createTray(); err != nil {
		return err
	}
	a.syncLaunchAtLogin()
	a.installPower()
	a.registerShortcuts()

	mygo.App.OnActivate(func(hasVisible bool) {
		if !hasVisible {
			a.showMain("", false, "")
		}
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.shutdown() })

	m.Start()
	m.Store.Subscribe(a.updateTray)
	a.applyAppearance()
	m.Prefs.Subscribe(func() {
		a.updateTray()
		a.applyAppearance()
		a.onMain(a.applyFloating)
	})
	go a.tickLoop()
	go a.rotateLoop()
	if a.selfOut == "" {
		a.upd.start(a) // 自检模式不检查更新
	}
	a.updateTray()
	if a.selfOut != "" {
		go a.runSelfTest(a.selfOut)
		return nil
	}
	a.onMain(func() {
		a.applyFloating()
		a.handleLaunchArgs()
	})
	return nil
}

// applyAppearance 把「外观」偏好同步给整个应用(NSApp.appearance)。
// 界面内容由各窗口的主题决定,但原生外壳(标题栏、毛玻璃、Popover 箭头与边框、系统控件、
// 右键菜单)只认应用级外观;不设置的话手动选浅色 / 深色时会出现「内容变了、外壳没变」的半切换。
func (a *App) applyAppearance() {
	src := mygo.ThemeSystem
	switch a.m.Prefs.Get().Appearance {
	case "light":
		src = mygo.ThemeLight
	case "dark":
		src = mygo.ThemeDark
	}
	a.appearanceMu.Lock()
	changed := a.appearanceSrc != string(src)
	a.appearanceSrc = string(src)
	a.appearanceMu.Unlock()
	if changed {
		mygo.Theme.SetSource(src)
	}
}

// shutdown 退出前清理:停调度、销毁托盘、注销快捷键。
func (a *App) shutdown() {
	select {
	case <-a.stop:
	default:
		close(a.stop)
	}
	mygo.GlobalShortcut.UnregisterAll()
	if a.m != nil {
		a.m.Stop()
	}
	if a.tray != nil {
		a.tray.Destroy()
	}
}

// onMain 异步切到主线程执行。
func (a *App) onMain(f func()) { go mygo.RunOnMain(f) }

// post 把函数切回界面线程(信号只能在那里读写)。
//
// 有窗口时借第一个窗口的 Update 执行(它会批量写信号并唤醒重绘),
// 并轻推其余窗口各重绘一次;没有窗口时直接在主线程执行。
func (a *App) post(f func()) {
	// 只在锁内拷贝窗口列表:Window 的方法要同步切到主线程,持锁调用会与主线程上的 track 互相等待而死锁。
	// 登记过的窗口都是已显示的(隐藏即销毁),无需再查询可见性。
	a.winMu.Lock()
	ws := append([]*mygo.Window(nil), a.wins...)
	a.winMu.Unlock()
	if len(ws) == 0 {
		go mygo.RunOnMain(f)
		return
	}
	ws[0].Update(f)
	for _, w := range ws[1:] {
		w.Update(func() {})
	}
}

// track 登记窗口(跨线程刷新用),窗口关闭时自动移除。
func (a *App) track(w *mygo.Window) {
	a.winMu.Lock()
	a.wins = append(a.wins, w)
	a.winMu.Unlock()
	w.OnClosed(func() {
		a.winMu.Lock()
		defer a.winMu.Unlock()
		for i, x := range a.wins {
			if x == w {
				a.wins = append(a.wins[:i], a.wins[i+1:]...)
				break
			}
		}
	})
}

// tickLoop 每秒推进界面的「当前时间」;没有窗口在看时不打扰界面线程。
func (a *App) tickLoop() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-a.stop:
			return
		case <-t.C:
			if a.m.VisibleWindows() > 0 {
				a.post(a.m.Tick)
			}
		}
	}
}

// rotateLoop 菜单栏轮播:开启且固定了多只时每 5 秒换一只。
func (a *App) rotateLoop() {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-a.stop:
			return
		case <-t.C:
			if gui.RotateEnabled(a.m.Prefs.Get()) {
				a.rotate.Add(1)
				a.updateTray()
			} else {
				a.rotate.Store(0)
			}
		}
	}
}

// handleLaunchArgs 处理调试 / 截图用的启动参数。
//
//	--show-main --show-settings --show-floating --show-popover --pin=sh000001,sz399001
func (a *App) handleLaunchArgs() {
	has := func(k string) bool {
		for _, x := range a.args {
			if x == k {
				return true
			}
		}
		return false
	}
	for _, x := range a.args {
		if v, ok := strings.CutPrefix(x, "--pin="); ok {
			list := strings.Split(v, ",")
			a.m.UpdatePrefs(func(p *corePrefs) { p.Pinned = list; p.TraySymbol = list[0] })
		}
		// 以下参数用于验收与截图:直接指定菜单栏的显示方式。
		if v, ok := strings.CutPrefix(x, "--tray="); ok {
			a.m.UpdatePrefs(func(p *corePrefs) { p.TrayContent = core.TrayContent(v) })
		}
		if v, ok := strings.CutPrefix(x, "--tray-metric="); ok {
			a.m.UpdatePrefs(func(p *corePrefs) { p.TrayMetric = core.TrayMetric(v) })
		}
		if v, ok := strings.CutPrefix(x, "--tray-label="); ok {
			a.m.UpdatePrefs(func(p *corePrefs) { p.MenuBarLabel = core.LabelMode(v) })
		}
		if v, ok := strings.CutPrefix(x, "--tray-arrow="); ok {
			a.m.UpdatePrefs(func(p *corePrefs) { p.TrayArrow = v == "1" })
		}
		if v, ok := strings.CutPrefix(x, "--tray-tint="); ok {
			a.m.UpdatePrefs(func(p *corePrefs) { p.TrayIconTint = v == "1" })
		}
	}
	if has("--show-floating") {
		a.m.UpdatePrefs(func(p *corePrefs) { p.FloatingVisible = true })
	}
	if has("--show-main") {
		a.showMain("", false, "")
	}
	if has("--show-settings") {
		a.showMain("", true, "")
	}
	if has("--show-popover") {
		time.AfterFunc(800*time.Millisecond, func() { a.onMain(a.togglePopover) })
	}
	if has("--update-now") {
		a.showMain("", true, "update")
		a.upd.updateNow(a)
	}
}
