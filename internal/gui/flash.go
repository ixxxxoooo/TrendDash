package gui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// flashDuration 价格变动闪色的淡出时长(同 Swift TickFlash 的 0.9s easeOut)。
const flashDuration = 900 * time.Millisecond

// tickFlash 返回一个随价格变动闪色的背景色:价格每变化一次,先跳到涨/跌色(22% 透明度)再淡出。
// 摸鱼模式下关闭闪色。必须在视图构造期调用(会创建 Watch)。
func (m *Model) tickFlash(q *ui.Signal[QuoteVM]) func() s.Color {
	ac := ui.NewAnimatedColor(s.Transparent, ui.Animation{Duration: flashDuration, Ease: ui.EaseOut, NonMotion: true})
	ui.Watch(func() int { return q.Get().Flash.Token }, func(tok, prev int) {
		if tok == prev || prev == 0 || m.Stealth.Peek() {
			return
		}
		ac.Jump(m.trendColor(q.Peek().Flash.Trend).Alpha(.22))
		ac.Set(s.Transparent)
	})
	return ac.Get
}
