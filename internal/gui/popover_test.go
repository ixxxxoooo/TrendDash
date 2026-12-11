package gui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPopoverRenders(t *testing.T) {
	m := newTestModel(t)
	tt := ui.NewTesterWith(m.PopoverView(), PopoverWidth, 480, ui.TesterOptions{})
	t.Cleanup(tt.Close)
	tt.Advance(100 * time.Millisecond)
	saveShot(t, tt, "popover-light")
	for _, want := range []string{"贵州茅台", "上证指数", "自选A", "退出程序"} {
		if !tt.HasText(want) {
			t.Errorf("Popover 缺少文本 %q,实际: %q", want, tt.Texts())
		}
	}
	checkClean(t, tt)
}
