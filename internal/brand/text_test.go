package brand

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"
)

func decode(t *testing.T, b []byte) *image.NRGBA {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return img.(*image.NRGBA)
}

// 把一张图里「有墨」的像素统计出来:数量、颜色主色。
func ink(img *image.NRGBA) (n int, r, g, b uint32) {
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i+3] > 128 {
			n++
			r += uint32(img.Pix[i])
			g += uint32(img.Pix[i+1])
			b += uint32(img.Pix[i+2])
		}
	}
	if n > 0 {
		r, g, b = r/uint32(n), g/uint32(n), b/uint32(n)
	}
	return
}

func TestRenderTextBasics(t *testing.T) {
	if !FontsAvailable() {
		t.Skip("系统字体不可用")
	}
	segs := []Seg{{"3629.10 -0.65%", ToneDown}}
	img := decode(t, RenderText(segs, TextStyle{RedUp: true, Dark: true}))
	if img.Bounds().Dy() != 36 {
		t.Fatalf("图高应为 36 像素: %d", img.Bounds().Dy())
	}
	n, r, g, b := ink(img)
	if n < 150 {
		t.Fatalf("应有足够多的墨点: %d", n)
	}
	// 红涨绿跌:下跌是绿色,深色栏用亮绿(#33d178)。
	if !(g > r+40 && g > b+20) {
		t.Errorf("下跌应为绿色: r=%d g=%d b=%d", r, g, b)
	}
	// 红涨绿跌反转后,下跌变红。
	img = decode(t, RenderText(segs, TextStyle{RedUp: false, Dark: true}))
	if _, r, g, _ := ink(img); !(r > g+40) {
		t.Errorf("绿涨红跌时下跌应为红色: r=%d g=%d", r, g)
	}
	// 宽度与 TextWidth 一致;MinWidth 只会撑宽。
	if w := TextWidth(segs); decode(t, RenderText(segs, TextStyle{})).Bounds().Dx() != w {
		t.Errorf("宽度应等于 TextWidth: %d", w)
	}
	if got := decode(t, RenderText(segs, TextStyle{MinWidth: 400})).Bounds().Dx(); got != 400 {
		t.Errorf("MinWidth 应撑宽到 400: %d", got)
	}
}

// 数字等宽:任何数字占同样的宽度,价格跳动时画布宽度不变。
func TestRenderTextDigitsTabular(t *testing.T) {
	if !FontsAvailable() {
		t.Skip("系统字体不可用")
	}
	a := TextWidth([]Seg{{"1111.11 +1.11%", ToneUp}})
	b := TextWidth([]Seg{{"0000.00 +0.00%", ToneUp}})
	c := TextWidth([]Seg{{"8888.88 +8.88%", ToneUp}})
	if a != b || b != c {
		t.Errorf("数字应等宽: %d %d %d", a, b, c)
	}
}

// 汉字名称、箭头、警示标记都能画出来;不同色调互不串色。
func TestRenderTextMixed(t *testing.T) {
	if !FontsAvailable() {
		t.Skip("系统字体不可用")
	}
	segs := []Seg{{"上证指数 ", ToneNeutral}, {"▼ ", ToneDown}, {"3629.10 -0.65%", ToneDown}, {" ⚠︎", ToneWarn}}
	b := RenderText(segs, TextStyle{RedUp: true})
	img := decode(t, b)
	if n, _, _, _ := ink(img); n < 300 {
		t.Fatalf("混合文字墨点太少: %d", n)
	}
	if dump := os.Getenv("TRENDDASH_TEXT_DUMP"); dump != "" {
		_ = os.WriteFile(dump, b, 0o644)
	}
}

// 分段文字的缓存键可以无损还原。
func TestSegsKeyRoundTrip(t *testing.T) {
	segs := []Seg{{"上证指数", ToneNeutral}, {" ", ToneNeutral}, {"▼", ToneDown}, {"3,629.10 -0.65%", ToneDown}, {"⚠︎", ToneWarn}}
	got := ParseSegsKey(SegsKey(segs))
	if len(got) != len(segs) {
		t.Fatalf("长度不一致: %v", got)
	}
	for i := range segs {
		if got[i] != segs[i] {
			t.Errorf("第 %d 段不一致: %+v vs %+v", i, got[i], segs[i])
		}
	}
	if SegsKey(segs) == SegsKey([]Seg{{"上证指数", ToneUp}}) {
		t.Error("色调不同键应不同")
	}
}
