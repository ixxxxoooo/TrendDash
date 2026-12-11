package app

import (
	"encoding/json"
	"log"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 自检模式(CI 冒烟测试与本地验收用):
//
//	TrendDash --selftest=smoke --selftest-out=/tmp/report.json
//
// 在真实窗口环境里依次打开 Popover、主窗口、悬浮窗,等待演示行情到达,
// 校验各部件是否就绪,写出 JSON 报告后自行退出。

// selfTestReport 自检报告。
type selfTestReport struct {
	OK bool `json:"ok"`
	// Finished 为 false 表示自检中途卡住,报告只是已完成部分的快照。
	Finished bool     `json:"finished"`
	Version  string   `json:"version"`
	Problems []string `json:"problems"`
	Checks   []string `json:"checks"`
	// 更新器是否可用(开发版为 false,正式安装包为 true)。
	UpdaterEnabled bool `json:"updaterEnabled"`
}

// selfTestArgs 解析 --selftest=模式 与 --selftest-out=路径。
func selfTestArgs(args []string) (mode, out string) {
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, "--selftest="); ok {
			mode = v
		}
		if v, ok := strings.CutPrefix(a, "--selftest-out="); ok {
			out = v
		}
	}
	if mode != "" && out == "" {
		out = os.TempDir() + "/trenddash-selftest.json"
	}
	return
}

// runSelfTest 执行自检并退出应用。
func (a *App) runSelfTest(out string) {
	rep := &selfTestReport{Version: a.version, UpdaterEnabled: mygo.Updater.Enabled()}
	// 每完成一项就落盘一次快照,即使中途卡死也能看到进度。
	flush := func() {
		rep.OK = rep.Finished && len(rep.Problems) == 0
		raw, _ := json.MarshalIndent(rep, "", "  ")
		_ = os.WriteFile(out, raw, 0o644)
	}
	check := func(name string, ok bool) {
		if ok {
			rep.Checks = append(rep.Checks, name)
		} else {
			rep.Problems = append(rep.Problems, name)
		}
		log.Printf("[自检] %s: %v", name, ok)
		flush()
	}
	onMain := func(f func()) {
		log.Printf("[自检] 等待主线程…")
		mygo.RunOnMain(f)
	}
	sleep := func(d time.Duration) { time.Sleep(d) }

	log.Printf("[自检] 开始")
	flush()
	onMain(func() { check("菜单栏图标已创建", a.tray != nil) })

	// 等演示行情到达(第一只固定标的有报价)。
	var got bool
	for i := 0; i < 30 && !got; i++ {
		for _, full := range a.m.Prefs.Get().Pinned {
			if sym, ok := data.ParseSymbol(full); ok {
				if _, ok := a.m.Store.Quote(sym); ok {
					got = true
				}
			}
		}
		if !got {
			sleep(500 * time.Millisecond)
		}
	}
	check("行情已到达", got)
	onMain(func() {
		info := a.m.Tray(0)
		check("菜单栏标题非空", info.Title != "")
	})

	onMain(a.togglePopover)
	sleep(1200 * time.Millisecond)
	onMain(func() {
		check("Popover 已打开", a.pop != nil)
		a.closePopover()
	})
	sleep(500 * time.Millisecond)
	onMain(func() { check("Popover 已关闭", a.pop == nil) })

	onMain(func() { a.showMain("", false, "") })
	sleep(1500 * time.Millisecond)
	onMain(func() {
		ok := a.main != nil && a.main.IsVisible()
		check("主窗口已显示", ok)
		if ok {
			w, h := a.main.Size()
			check("主窗口尺寸合理", w >= mainMinW && h >= mainMinH)
		}
	})

	onMain(func() {
		a.m.UpdatePrefs(func(p *corePrefs) { p.FloatingVisible = true })
		a.applyFloating()
	})
	sleep(1200 * time.Millisecond)
	onMain(func() {
		ok := a.float != nil && a.float.IsVisible()
		check("悬浮窗已显示", ok)
		if ok {
			x, y := a.float.Position()
			onScreen := false
			for _, d := range mygo.Screen.Displays() {
				if x >= d.Bounds.X && y >= d.Bounds.Y && x < d.Bounds.X+d.Bounds.Width && y < d.Bounds.Y+d.Bounds.Height {
					onScreen = true
				}
			}
			check("悬浮窗在屏幕内", onScreen)
		}
	})

	// 老板键往返:隐藏 → 恢复。
	onMain(a.toggleBossKey)
	sleep(600 * time.Millisecond)
	onMain(func() { check("老板键隐藏全部窗口", a.main == nil && a.float == nil) })
	onMain(a.toggleBossKey)
	sleep(1200 * time.Millisecond)
	onMain(func() { check("老板键恢复窗口", a.main != nil && a.float != nil) })

	rep.Finished = true
	flush()
	mygo.App.Exit(0)
}
