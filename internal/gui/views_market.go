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
	ViewLimit = "limit" // 涨跌停(涨停板 / 跌停板 / 炸板)
	ViewLHB   = "lhb"   // 龙虎榜
)

// 占位实现:由后续任务替换为真实视图。
func placeholderView(title string) {
	ui.Text(title).Style(s.FontSize(22), s.FontWeight(s.Bold))
}
