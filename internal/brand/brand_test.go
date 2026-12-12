package brand

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 菜单栏图标:各种状态都应生成合法的 36x36 PNG;模板图标只有 alpha,着色图标随涨跌与红绿习惯变化。
func TestGlyph(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, kind := range []int{KindTemplate, KindUp, KindDown, KindFlat} {
			b, tmpl := Glyph(kind, true, false, dark)
			img, err := png.Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatalf("kind=%d: PNG 无法解码: %v", kind, err)
			}
			if r := img.Bounds(); r.Dx() != 36 || r.Dy() != 36 {
				t.Errorf("kind=%d: 尺寸应为 36x36,实际 %v", kind, r)
			}
			if tmpl != (kind == KindTemplate) {
				t.Errorf("kind=%d: 只有默认图标是模板图标", kind)
			}
			opaque := 0
			for y := 0; y < 36; y++ {
				for x := 0; x < 36; x++ {
					r, g, bl, a := img.At(x, y).RGBA()
					if a > 0 {
						opaque++
					}
					if kind == KindTemplate && a > 0 && (r|g|bl) != 0 {
						t.Fatalf("模板图标必须是纯黑 + alpha,(%d,%d) 有颜色", x, y)
					}
				}
			}
			if opaque < 120 {
				t.Errorf("kind=%d: 图形几乎为空(%d 像素)", kind, opaque)
			}
		}
	}

	// 红涨绿跌下,上涨为红;反过来为绿;摸鱼模式降饱和。取折线终点的实心圆中心。
	px := func(redUp, stealth bool, kind int) (r, g uint32) {
		raw, _ := Glyph(kind, redUp, stealth, false)
		img, _ := png.Decode(bytes.NewReader(raw))
		r, g, _, _ = img.At(30, 8).RGBA() // 圆心 (14.8,4.0)pt × 2
		return r >> 8, g >> 8
	}
	if r, g := px(true, false, KindUp); r < 200 || g > 80 {
		t.Errorf("红涨绿跌下上涨应为红色,实际 r=%d g=%d", r, g)
	}
	if r, g := px(false, false, KindUp); g < 120 || r > 60 {
		t.Errorf("绿涨红跌下上涨应为绿色,实际 r=%d g=%d", r, g)
	}
	r1, g1 := px(true, false, KindUp)
	r2, g2 := px(true, true, KindUp)
	if r1-g1 <= r2-g2 {
		t.Error("摸鱼模式的颜色应比正常模式更不饱和")
	}

	a, _ := Glyph(KindUp, true, false, false)
	b, _ := Glyph(KindUp, true, false, false)
	if &a[0] != &b[0] {
		t.Error("相同参数应命中缓存")
	}
}

// 文字模式的占位图必须几乎零宽、全透明。
func TestBlankGlyph(t *testing.T) {
	b, tmpl := Glyph(KindBlank, true, false, false)
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if tmpl {
		t.Error("占位图不应是模板图标")
	}
	if r := img.Bounds(); r.Dx() != 1 || r.Dy() < 256 {
		t.Errorf("占位图应是极窄的竖条,实际 %v", r)
	}
	for y := 0; y < img.Bounds().Dy(); y++ {
		if _, _, _, a := img.At(0, y).RGBA(); a != 0 {
			t.Fatal("占位图必须全透明")
		}
	}
}

func TestKind(t *testing.T) {
	cases := []struct {
		text, tint, has bool
		trend           data.Trend
		want            int
	}{
		{true, true, true, data.TrendUp, KindBlank},
		{false, false, true, data.TrendUp, KindTemplate},
		{false, true, false, data.TrendUp, KindFlat},
		{false, true, true, data.TrendUp, KindUp},
		{false, true, true, data.TrendDown, KindDown},
		{false, true, true, data.TrendFlat, KindFlat},
	}
	for i, c := range cases {
		if got := Kind(c.text, c.tint, c.has, c.trend); got != c.want {
			t.Errorf("用例 %d: 期望 %d,实际 %d", i, c.want, got)
		}
	}
}

// 应用图标:四角透明、中心不透明、红色端点位置正确、阴影落在板的下方。
func TestAppIcon(t *testing.T) {
	const size = 256
	img := AppIcon(size)
	at := func(x, y float64) (r, g, b, a uint8) {
		c := img.NRGBAAt(int(x*size/1024), int(y*size/1024))
		return c.R, c.G, c.B, c.A
	}
	if _, _, _, a := at(10, 10); a != 0 {
		t.Error("四角应透明")
	}
	if _, _, _, a := at(512, 512); a != 255 {
		t.Error("中心应不透明")
	}
	if r, g, b, a := at(772, 292); a != 255 || r < 240 || g < 60 || g > 110 || b < 80 || b > 130 {
		t.Errorf("端点应是 #FF5468,实际 %d,%d,%d,%d", r, g, b, a)
	}
	// 板下沿之外 20px 处应有半透明阴影,而上沿之外同样距离没有。
	if _, _, _, a := at(512, 944); a == 0 || a == 255 {
		t.Errorf("板下方应有半透明阴影,实际 alpha=%d", a)
	}
	if _, _, _, a := at(512, 80); a != 0 {
		t.Errorf("板上方不应有阴影,实际 alpha=%d", a)
	}
}
