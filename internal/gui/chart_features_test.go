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
