package gui

import "testing"

func TestKLineViewClamp(t *testing.T) {
	cases := []struct {
		name string
		in   klineView
		n    int
		want klineView
	}{
		{"默认", klineView{Count: 90}, 600, klineView{Count: 90}},
		{"根数过多封顶 9000", klineView{Count: 20000}, 600, klineView{Count: 600}},
		{"根数过少至 20", klineView{Count: 5}, 600, klineView{Count: 20}},
		{"数据不足时一屏不超过总根数", klineView{Count: 90}, 50, klineView{Count: 50}},
		{"向前翻到头", klineView{Count: 90, Off: 9999}, 600, klineView{Count: 90, Off: 510}},
		{"不能向后翻过最新", klineView{Count: 90, Off: -7}, 600, klineView{Count: 90}},
	}
	for _, c := range cases {
		if got := c.in.clamp(c.n); got != c.want {
			t.Errorf("%s:clamp(%+v, %d) = %+v,应为 %+v", c.name, c.in, c.n, got, c.want)
		}
	}
}

func TestKLineViewWindow(t *testing.T) {
	v := klineView{Count: 90}
	if s, e := v.window(600); s != 510 || e != 600 {
		t.Errorf("默认应取最后 90 根,实际 [%d,%d)", s, e)
	}
	if s, e := v.panBars(100, 600).window(600); s != 410 || e != 500 {
		t.Errorf("向前翻 100 根应为 [410,500),实际 [%d,%d)", s, e)
	}
	if s, e := v.panBars(10_000, 600).window(600); s != 0 || e != 90 {
		t.Errorf("翻到头应为 [0,90),实际 [%d,%d)", s, e)
	}
	if s, e := v.window(0); s != 0 || e != 0 {
		t.Errorf("无数据应为空窗口,实际 [%d,%d)", s, e)
	}
}

func TestKLineViewZoom(t *testing.T) {
	v := klineView{Count: 90}
	z := v.zoomBy(1.4, .5, 600)
	if z.Count <= 90 || z.Count > 300 {
		t.Errorf("缩小应显示更多根,实际 %d", z.Count)
	}
	in := v.zoomBy(0.7, .5, 600)
	if in.Count >= 90 || in.Count < klineMinCount {
		t.Errorf("放大应显示更少根,实际 %d", in.Count)
	}
	// 放到极限后不再变化。
	x := v
	for range 30 {
		x = x.zoomBy(0.5, .5, 600)
	}
	if x.Count != klineMinCount {
		t.Errorf("连续放大应停在 %d,实际 %d", klineMinCount, x.Count)
	}
	// 以右端为锚点缩放时,最新一根保持在原位(Off 不变)。
	if r := v.zoomBy(1.5, 1, 600); r.Off != 0 {
		t.Errorf("右端锚点缩放不应改变 Off,实际 %d", r.Off)
	}
	// 以中点为锚点缩放时,中点那根大致不动。
	base := klineView{Count: 100, Off: 200}
	mid := 600 - 200 - 50 // 窗口中点的绝对序号
	z2 := base.zoomBy(1.4, .5, 600)
	s, e := z2.window(600)
	if m := (s + e) / 2; m < mid-2 || m > mid+2 {
		t.Errorf("中点锚点缩放后窗口中心应约为 %d,实际 %d", mid, m)
	}
	// 极小的缩放幅度也要至少动一根,否则按钮「按了没反应」。
	if got := v.zoomBy(1.001, .5, 600); got.Count != 91 {
		t.Errorf("微小缩小应至少多一根,实际 %d", got.Count)
	}
}

func TestKLineViewIsDefault(t *testing.T) {
	if !defaultKLineView(90).isDefault(90) {
		t.Error("默认视图应判定为默认")
	}
	if (klineView{Count: 90, Off: 3}).isDefault(90) || (klineView{Count: 60}).isDefault(90) {
		t.Error("翻动或缩放过的视图不应判定为默认")
	}
}
