package gui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 动效系统:与原型 prototype/css/app.css「5. 动效系统与 Liquid Glass」的变量一一对应。
//
// 设计要点(为什么以前会卡顿):
//  1. 展开 / 收起必须是「高度动画」,不能让内容瞬间出现再把下面的行顶下去;
//  2. 出入场只动 transform / opacity / 高度,颜色另走一条短曲线;
//  3. 悬停有「停留」与「离开宽限」两段延迟,鼠标划过列表时不会逐行抖动;
//  4. 展开前就开始加载数据,展开时内容已就位,不会在动画途中又长高一次。
const (
	durExpand   = 300 * time.Millisecond // --dur-expand
	durCollapse = 220 * time.Millisecond // --dur-collapse
	durFade     = 180 * time.Millisecond // --dur-fade

	dwellPopover = 350 * time.Millisecond // --dwell-popover:悬停多久才展开(菜单栏弹窗)
	dwellFloat   = 250 * time.Millisecond // --dwell-float:悬停多久才展开(悬浮窗)
	dwellSwitch  = 120 * time.Millisecond // 已有行展开时,切到另一行的等待(悬浮窗)
	leaveGrace   = 100 * time.Millisecond // --leave-grace:离开后多久才收起(鼠标掠过缝隙不闪)
)

var (
	// easeSnappy 与 ui.Snappy 手感一致、没有回弹的曲线:--ease-snappy。
	easeSnappy = ui.CubicBezier(.22, 1, .36, 1)
	// easeSmooth 颜色渐变用:--ease-smooth。
	easeSmooth = ui.CubicBezier(.4, 0, .2, 1)

	// expandMotion 展开区的出入场:高度 300ms 展开 / 220ms 收起,同时淡入淡出。
	expandMotion = &ui.Transition{
		Animation:    ui.Animation{Duration: durExpand, Ease: easeSnappy},
		ExitDuration: durCollapse,
	}
	// fadeMotion 悬停高亮等颜色变化:180ms 平滑渐变,只动颜色。
	fadeMotion = &ui.Transition{
		Animation: ui.Animation{Duration: durFade, Ease: easeSmooth},
		Colors:    true,
	}
)

// floatCardMotionDur 悬浮窗卡片随展开行变高 / 变矮的时长。
const floatCardMotionDur = 260 * time.Millisecond

// floatCardMotion 悬浮窗卡片:高度、透明度(淡出淡入)与底色一起渐变。
var floatCardMotion = &ui.Transition{
	Animation: ui.Animation{Duration: floatCardMotionDur, Ease: easeSnappy},
	Height:    true, Opacity: true, Colors: true,
}

// expandAttrs 给「会展开 / 收起」的区块:进入时从 0 高度长出并淡入,离开时收回并淡出,
// 它下面的行随之平滑上下移动(而不是瞬间跳一下)。
var expandAttrs = s.Of(
	ui.Animate(expandMotion),
	s.Enter(s.Collapse(true), s.Opacity(0)),
	s.Exit(s.Collapse(true), s.Opacity(0)),
)

// fadeColors 让背景 / 文字 / 边框颜色的变化(悬停、选中)平滑渐变。
var fadeColors = ui.Animate(fadeMotion)
