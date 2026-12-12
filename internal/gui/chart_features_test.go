package gui

import (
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
	if err := tt.Click("日"); err != nil {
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

// 图表模式条:分时、日、周、月、5日、5分、15分、30分、60分,不再有「5日K」。
func TestChartModeOrder(t *testing.T) {
	_, tt := newMainTester(t)
	want := []string{"分时", "日", "周", "月", "5日", "5分", "15分", "30分", "60分"}
	last := float32(-1)
	for _, w := range want {
		r, ok := tt.Find(w)
		if !ok {
			t.Fatalf("缺少图表模式 %q", w)
		}
		if r.X <= last {
			t.Errorf("模式 %q 顺序不对(x=%.1f 应在 %.1f 之后)", w, r.X, last)
		}
		last = r.X
	}
	for _, gone := range []string{"5日K", "日K", "周K", "月K"} {
		if tt.HasText(gone) {
			t.Errorf("不应再出现 %q", gone)
		}
	}
}
