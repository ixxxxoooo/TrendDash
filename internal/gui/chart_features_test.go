package gui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFiveDayAndHistBadgeShots(t *testing.T) {
	_, tt := newMainTester(t)
	if err := tt.Click("5日"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	saveShot(t, tt, "chart-five-day")
	if err := tt.Click("日K"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	r, ok := tt.Find("回到最新")
	if !ok {
		t.Fatal("无 K 线控件")
	}
	tt.MoveTo(ui.Point{X: r.X + 100, Y: r.Y + 160})
	settle(tt)
	saveShot(t, tt, "chart-kline-tip")
}

// 「5日K」= 最近 5 个交易日的 30 分钟 K 线(约 40 根),不是 5 日分时,也不是 5 根日 K。
func TestFiveDayKIsThirtyMinuteBars(t *testing.T) {
	_, tt := newMainTester(t)
	if err := tt.Click("5日K"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	saveShot(t, tt, "chart-five-day-k")
	text := strings.Join(tt.Texts(), "|")
	if !strings.Contains(text, " · 40/") { // 区间文字形如「… · 40/600」,表示一屏 40 根
		t.Errorf("5日K 一屏应为 40 根 30 分钟 K 线,文本: %q", text)
	}
	checkClean(t, tt)
}
