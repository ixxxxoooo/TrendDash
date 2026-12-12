package app

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/gui"
)

// corePrefs 偏好数据的别名,缩短书写。
type corePrefs = core.PrefsData

// 主窗口与悬浮窗的几何参数(DIP)。
const (
	mainMinW = 860
	mainMinH = 560
	// floatMargin 悬浮窗默认离屏幕右上角的边距。
	floatMargin = 16
)

// ---------- Popover ----------

// togglePopover 打开或关闭菜单栏 Popover(主线程)。
func (a *App) togglePopover() {
	if a.pop != nil {
		a.pop.Close()
		return
	}
	if a.tray == nil {
		return
	}
	w := mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:       a.tray,
		Placement:  mygo.PlacementBottom,
		Gap:        4,
		Width:      gui.PopoverWidth,
		Height:     420,
		FitContent: true,
		MinHeight:  160,
		MaxHeight:  640,
		Focusable:  true,
		Shadow:     true,
		Popover:    true,
		Content:    ui.View(a.m.PopoverView()),
	})
	a.pop = w
	a.track(w)
	a.m.WindowShown() // 打开时补一次行情(盘后唯一的请求来源)
	w.OnClosed(func() {
		if a.pop == w {
			a.pop = nil
		}
		a.m.WindowHidden()
	})
}

// closePopover 关闭 Popover(若已打开)。
func (a *App) closePopover() {
	if a.pop != nil {
		a.pop.Close()
	}
}

// ---------- 主窗口 ----------

// showMain 打开(或激活)主窗口;sym 非空时选中该标的,settings 为真时停在设置页。
func (a *App) showMain(sym string, settings bool, section string) {
	a.closePopover()
	a.post(func() {
		if settings {
			a.m.ShowSettings(section)
		} else {
			a.m.SelectSymbol(sym)
		}
	})
	if a.main != nil {
		a.main.Show()
		a.main.Focus()
		mygo.App.Focus()
		return
	}
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyRegular)
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:         appName,
		Width:         gui.MainWidth,
		Height:        gui.MainHeight,
		MinWidth:      mainMinW,
		MinHeight:     mainMinH,
		StateKey:      "main",
		TitleBarStyle: mygo.TitleBarHiddenInset,
		Vibrancy:      mygo.VibrancySidebar,
		Content:       ui.View(a.m.MainWindowView()),
	})
	a.main = w
	a.track(w)
	a.m.WindowShown()
	w.OnClosed(func() {
		if a.main == w {
			a.main = nil
			mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
		}
		a.m.WindowHidden()
	})
	mygo.App.Focus()
}

// ---------- 悬浮窗 ----------

// applyFloating 按偏好显示/隐藏悬浮窗并同步点击穿透(主线程)。
func (a *App) applyFloating() {
	p := a.m.Prefs.Get()
	want := p.FloatingVisible && !a.boss
	switch {
	case want && a.float == nil:
		a.openFloating(p)
	case !want && a.float != nil:
		a.float.Close()
	}
	if a.float != nil && a.float.IgnoresMouseEvents() != p.FloatingClickThrough {
		a.float.SetIgnoreMouseEvents(p.FloatingClickThrough)
	}
}

// floatingSizeNow 按当前偏好算出悬浮窗主体的初始尺寸。
func (a *App) floatingSizeNow(p corePrefs) (float32, float32) {
	return gui.FloatSize(p.FloatingStyle, len(a.m.FloatingSymbols()), false)
}

// floatingOrigin 悬浮窗左上角位置:优先用上次记住且仍在某块屏幕上的位置,否则放主屏右上角。
func (a *App) floatingOrigin(p corePrefs, w, h int) mygo.Point {
	if p.FloatingOriginX != nil && p.FloatingOriginY != nil {
		x, y := int(*p.FloatingOriginX), int(*p.FloatingOriginY)
		probe := mygo.Rectangle{X: x, Y: y, Width: w, Height: h}
		for _, d := range mygo.Screen.Displays() {
			if intersects(d.WorkArea, probe) {
				return mygo.Point{X: x, Y: y}
			}
		}
	}
	d := mygo.Screen.PrimaryDisplay()
	return mygo.Point{X: d.WorkArea.X + d.WorkArea.Width - w - floatMargin, Y: d.WorkArea.Y + floatMargin}
}

// intersects 两个矩形是否相交。
func intersects(a, b mygo.Rectangle) bool {
	return a.X < b.X+b.Width && b.X < a.X+a.Width && a.Y < b.Y+b.Height && b.Y < a.Y+a.Height
}

// openFloating 创建悬浮窗:无边框、透明、置顶、不抢焦点,并记住拖动后的位置。
func (a *App) openFloating(p corePrefs) {
	fw, fh := a.floatingSizeNow(p)
	a.floatW, a.floatH = fw, fh
	pos := a.floatingOrigin(p, int(fw), int(fh))
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:             appName + " 悬浮窗",
		Width:             int(fw),
		Height:            int(fh),
		UseContentSize:    true,
		Position:          &pos,
		Frameless:         true,
		Transparent:       true,
		AlwaysOnTop:       true,
		Panel:             true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		IgnoreMouseEvents: p.FloatingClickThrough,
		Content:           ui.View(a.m.FloatingView()),
	})
	a.float = w
	a.track(w)
	a.m.WindowShown()
	w.OnMove(func() { a.rememberFloatingOrigin(w) })
	w.OnClosed(func() {
		if a.float == w {
			a.float = nil
		}
		a.m.WindowHidden()
		// 用户在系统层面关掉了悬浮窗(不是通过偏好)时,同步偏好,避免下次误以为还开着。
		if a.m.Prefs.Get().FloatingVisible && !a.boss && !a.quitting() {
			a.m.UpdatePrefs(func(p *corePrefs) { p.FloatingVisible = false })
		}
	})
}

// quitting 应用是否正在退出。
func (a *App) quitting() bool {
	select {
	case <-a.stop:
		return true
	default:
		return false
	}
}

// rememberFloatingOrigin 拖动结束后(停 400ms)把悬浮窗位置写入偏好。
func (a *App) rememberFloatingOrigin(w *mygo.Window) {
	if a.floatSave != nil {
		a.floatSave.Stop()
	}
	a.floatSave = time.AfterFunc(400*time.Millisecond, func() {
		a.onMain(func() {
			if a.float != w {
				return
			}
			// 记住的是「卡片」左上角:分类面板展开时窗口会向左加宽,不能把加宽后的左边缘当作位置。
			x, y := w.Position()
			ww, _ := w.Size()
			cardW, _ := a.floatingSizeNow(a.m.Prefs.Get())
			fx, fy := float64(x+ww-int(cardW+0.5)), float64(y)
			a.m.UpdatePrefs(func(p *corePrefs) { p.FloatingOriginX, p.FloatingOriginY = &fx, &fy })
		})
	})
}

// resizeFloating 悬浮窗内容尺寸变化(切换形态、展开行、分类面板)时调整窗口,保持右上角不动。
func (a *App) resizeFloating(w, h float32) {
	a.floatW, a.floatH = w, h
	if a.float == nil {
		return
	}
	ow, _ := a.float.Size()
	x, y := a.float.Position()
	nw, nh := int(w+0.5), int(h+0.5)
	if nw == ow {
		a.float.SetContentSize(nw, nh)
		return
	}
	a.float.SetContentSize(nw, nh)
	a.float.SetPosition(x+ow-nw, y)
}

// floatDragBegin 按下悬浮窗时记下鼠标与窗口的屏幕位置。
func (a *App) floatDragBegin() {
	if a.float == nil {
		return
	}
	c := mygo.Screen.CursorScreenPoint()
	x, y := a.float.Position()
	a.dragCursor, a.dragWin = c, mygo.Point{X: x, Y: y}
}

// floatDragMove 窗口跟着鼠标走:新位置 = 按下时的窗口位置 + 鼠标相对按下点的位移。
// 用屏幕绝对坐标算,窗口移动本身不会影响下一次计算,不会越拖越偏。
func (a *App) floatDragMove() {
	if a.float == nil {
		return
	}
	c := mygo.Screen.CursorScreenPoint()
	a.float.SetPosition(a.dragWin.X+c.X-a.dragCursor.X, a.dragWin.Y+c.Y-a.dragCursor.Y)
}

// ---------- 老板键 ----------

// toggleBossKey 老板键:一键隐藏 Popover、主窗口与悬浮窗;再按一次恢复(主线程)。
func (a *App) toggleBossKey() {
	if a.boss {
		a.boss = false
		if a.bossMain {
			a.showMain("", false, "")
		}
		a.applyFloating()
		return
	}
	a.bossMain = a.main != nil
	a.boss = true
	a.closePopover()
	if a.main != nil {
		a.main.Close()
	}
	a.applyFloating()
}
