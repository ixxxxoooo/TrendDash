package gui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 主窗口右侧的「市场」视图。
const (
	ViewList  = ""      // 标的详情
	ViewBoard = "board" // 市场看板
	ViewNews  = "news"  // 快讯
	ViewLHB   = "lhb"   // 龙虎榜
)

// 占位实现:由后续任务替换为真实视图。
func (m *Model) boardView(c *ui.Context) { placeholderView("市场看板") }
func (m *Model) newsView(c *ui.Context)  { placeholderView("快讯") }
func (m *Model) lhbView(c *ui.Context)   { placeholderView("龙虎榜") }

func placeholderView(title string) {
	ui.Text(title).Style(s.FontSize(22), s.FontWeight(s.Bold))
}
