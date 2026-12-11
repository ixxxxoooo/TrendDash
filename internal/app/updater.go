package app

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/ixxxxoooo/TrendDash/internal/gui"
)

// 自动更新:基于 MyGO 的签名更新(mygo.json 的 updates)。
//
// CI 用私钥给每个版本签名,连同清单 update-darwin-universal.json 发布到 GitHub Release;
// 应用定时读取最新 Release 的清单,有新版本时在设置页「软件更新」里提示,
// 点击「立即更新并重启」后下载、校验签名、原地替换并重启。

// 自动检查间隔与首次检查延迟。
const (
	autoCheckInterval = 6 * time.Hour
	autoCheckDelay    = 15 * time.Second
)

// updater 保存更新流程的内部状态(界面只看 Model.Update 信号)。
type updater struct {
	mu      sync.Mutex
	state   gui.UpdateState
	pending *mygo.Update
	busy    bool // 正在检查或安装,互斥
}

// start 启动后台自动检查,并在应用稳定运行后确认本次(更新后)启动成功。
func (u *updater) start(a *App) {
	go func() {
		select {
		case <-a.stop:
			return
		case <-time.After(8 * time.Second):
		}
		mygo.Updater.ConfirmStart() // 菜单栏应用没有首窗口确认,运行稳定后主动确认
	}()
	go func() {
		wait := autoCheckDelay
		for {
			select {
			case <-a.stop:
				return
			case <-time.After(wait):
			}
			if a.m.Prefs.Get().AutoCheckUpdates {
				u.check(a, false)
			}
			wait = autoCheckInterval
		}
	}()
}

// set 更新内部状态并把它投递到界面信号。
func (u *updater) set(a *App, fn func(*gui.UpdateState)) {
	u.mu.Lock()
	fn(&u.state)
	st := u.state
	u.mu.Unlock()
	a.post(func() { a.m.Update.Set(st) })
}

// begin 尝试进入忙碌状态,已在忙时返回 false。
func (u *updater) begin() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.busy {
		return false
	}
	u.busy = true
	return true
}

func (u *updater) end() {
	u.mu.Lock()
	u.busy = false
	u.mu.Unlock()
}

// check 检查更新;manual 为真表示用户主动触发(失败要提示,忽略已跳过的版本)。
func (u *updater) check(a *App, manual bool) {
	if !mygo.Updater.Enabled() {
		if manual {
			u.set(a, func(s *gui.UpdateState) {
				s.Phase = gui.UpdateFailed
				s.Err = "当前为开发版,或应用所在位置不可写(如直接从安装盘运行),无法自动更新"
			})
		}
		return
	}
	if !u.begin() {
		return
	}
	go func() {
		defer u.end()
		if manual {
			u.set(a, func(s *gui.UpdateState) { s.Phase = gui.UpdateChecking; s.Err = "" })
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		up, err := mygo.Updater.Check(ctx)
		now := time.Now()
		if err != nil {
			if manual {
				u.set(a, func(s *gui.UpdateState) { s.Phase = gui.UpdateFailed; s.Err = "检查更新失败:" + err.Error() })
			}
			return
		}
		a.m.UpdatePrefs(func(p *corePrefs) { p.LastUpdateCheck = now })
		stamp := now.Format("1月2日 15:04")
		if up == nil {
			u.mu.Lock()
			u.pending = nil
			u.mu.Unlock()
			u.set(a, func(s *gui.UpdateState) {
				s.Phase, s.Err, s.CheckedAt = gui.UpdateUpToDate, "", stamp
			})
			return
		}
		if !manual && a.m.Prefs.Get().SkippedUpdateVersion == up.Version {
			u.set(a, func(s *gui.UpdateState) { s.Phase, s.CheckedAt = gui.UpdateUpToDate, stamp })
			return
		}
		u.mu.Lock()
		u.pending = up
		u.mu.Unlock()
		u.set(a, func(s *gui.UpdateState) {
			s.Phase, s.Version, s.Notes, s.Err, s.CheckedAt = gui.UpdateAvailable, up.Version, up.Notes, "", stamp
		})
	}()
}

// install 下载 → 校验签名 → 替换 → 重启。
func (u *updater) install(a *App) {
	u.mu.Lock()
	up := u.pending
	u.mu.Unlock()
	if up == nil || !u.begin() {
		return
	}
	go func() {
		defer u.end()
		u.set(a, func(s *gui.UpdateState) { s.Phase, s.Progress, s.Err = gui.UpdateDownloading, 0, "" })
		var last time.Time
		err := up.Install(context.Background(), func(done, total int64) {
			if total <= 0 {
				return
			}
			pct := float64(done) * 100 / float64(total)
			if pct >= 100 {
				u.set(a, func(s *gui.UpdateState) { s.Phase, s.Progress = gui.UpdateVerifying, 100 })
				return
			}
			if time.Since(last) < 100*time.Millisecond {
				return
			}
			last = time.Now()
			u.set(a, func(s *gui.UpdateState) { s.Phase, s.Progress = gui.UpdateDownloading, pct })
		})
		if err != nil {
			u.set(a, func(s *gui.UpdateState) { s.Phase, s.Err = gui.UpdateFailed, failText(err) })
			return
		}
		u.set(a, func(s *gui.UpdateState) { s.Phase = gui.UpdateInstalling })
		time.Sleep(800 * time.Millisecond) // 让「正在安装并重启」的状态被看见
		a.onMain(func() { mygo.App.Relaunch() })
	}()
}

// failText 把更新错误翻成用户可读的话。
func failText(err error) string {
	msg := err.Error()
	low := strings.ToLower(msg)
	if strings.Contains(low, "signature") || strings.Contains(low, "verify") || strings.Contains(low, "签名") {
		return "签名校验失败,已放弃本次更新:" + msg
	}
	return "更新失败:" + msg
}

// skip 跳过当前提示的版本:记入偏好,自动检查不再提示它。
func (u *updater) skip(a *App) {
	u.mu.Lock()
	version := u.state.Version
	u.pending = nil
	u.mu.Unlock()
	a.m.UpdatePrefs(func(p *corePrefs) { p.SkippedUpdateVersion = version })
	u.set(a, func(s *gui.UpdateState) { s.Phase, s.Version, s.Notes = gui.UpdateUpToDate, "", "" })
}

// menuTitle 托盘/应用菜单里更新项的标题。
func (u *updater) menuTitle() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.state.Phase == gui.UpdateAvailable {
		return "发现新版本 v" + strings.TrimPrefix(u.state.Version, "v") + "…"
	}
	return "检查更新…"
}

// menuAction 点击更新菜单项:打开设置页的「软件更新」分区,并触发一次手动检查。
func (u *updater) menuAction(a *App) {
	a.showMain("", true, "update")
	u.mu.Lock()
	avail := u.state.Phase == gui.UpdateAvailable
	u.mu.Unlock()
	if !avail {
		u.check(a, true)
	}
}

// updateNow 调试用:检查并在有新版本时立即安装(--update-now)。
func (u *updater) updateNow(a *App) {
	go func() {
		u.check(a, true)
		for i := 0; i < 60; i++ {
			time.Sleep(500 * time.Millisecond)
			u.mu.Lock()
			avail, busy := u.state.Phase == gui.UpdateAvailable, u.busy
			u.mu.Unlock()
			if busy {
				continue
			}
			if avail {
				u.install(a)
			}
			return
		}
	}()
}
