// Package brand 品牌图形:应用图标与菜单栏图标。
// 两者的坐标与原型「品牌与应用图标」页(prototype/js/core.js 的 TD.logo / TD.glyph)一一对应。
package brand

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 菜单栏图标(18pt 网格,@2x 36 像素)。
//
// 规则:文字与图标互斥。文字模式不显示图标(用一张几乎零宽的透明图占位,
// 因为 MyGO 的托盘接口不能清除图标);仅图标模式显示品牌图标:默认是单色
// 模板图标(由系统按菜单栏明暗着色),用户可选让它按涨跌着色。
//
// 图形坐标与原型「品牌与应用图标」页、scripts/genicon 使用同一组 18pt 网格坐标:
// 折线 (2.6,11.4)(6.2,8.0)(8.8,10.0)(12.2,5.8)(14.8,4.0) 线宽 1.7;
// 端点 r=2.0,周围 r=3.0 隔离环;4 段虚线基线 y=15、线宽 1.2。

const (
	iconSize  = 36 // 像素(18pt @2x)
	iconScale = 4  // 超采样倍数,用来做抗锯齿
	gridPt    = 18.0
)

// 图标种类。
const (
	KindTemplate = iota // 单色模板图标
	KindUp              // 着色:上涨
	KindDown            // 着色:下跌
	KindFlat            // 着色:平盘 / 暂无行情
	KindBlank           // 文字模式占位的透明图
)

var (
	glyphLine = [][2]float64{{2.6, 11.4}, {6.2, 8.0}, {8.8, 10.0}, {12.2, 5.8}, {14.8, 4.0}}
	glyphDot  = [2]float64{14.8, 4.0}
	// 虚线基线:每段给出圆角中心线的起止 x(y 固定 15)。
	glyphDashes = [][2]float64{{3.2, 4.4}, {7.0, 8.2}, {10.8, 12.0}, {14.6, 15.8}}
)

const (
	glyphLineW  = 1.7
	glyphDotR   = 2.0
	glyphRingR  = 3.0
	glyphDashY  = 15.0
	glyphDashW  = 1.2
	blankHeight = 512
)

// iconKey 是图标缓存的键。
type iconKey struct {
	kind  int
	dark  bool
	redUp bool
	muted bool
}

var (
	iconMu    sync.Mutex
	iconCache = map[iconKey][]byte{}
)

// Kind 根据涨跌与偏好决定图标种类。
func Kind(text, tint, has bool, t data.Trend) int {
	switch {
	case text:
		return KindBlank
	case !tint:
		return KindTemplate
	case !has:
		return KindFlat
	case t == data.TrendUp:
		return KindUp
	case t == data.TrendDown:
		return KindDown
	}
	return KindFlat
}

// Glyph 返回菜单栏图标的 PNG;第二个返回值表示是否模板图标。
func Glyph(kind int, redUp, stealth, dark bool) ([]byte, bool) {
	k := iconKey{kind: kind}
	if kind != KindTemplate && kind != KindBlank {
		k.dark, k.redUp, k.muted = dark, redUp, stealth
	}
	iconMu.Lock()
	defer iconMu.Unlock()
	b, ok := iconCache[k]
	if !ok {
		if kind == KindBlank {
			b = renderBlank()
		} else {
			b = renderGlyph(k)
		}
		iconCache[k] = b
	}
	return b, kind == KindTemplate
}

// arrowColor 取着色图标颜色:与界面里的红/绿一致,深色菜单栏用亮一档,摸鱼模式降饱和。
func arrowColor(k iconKey) color.RGBA {
	up := k.kind == KindUp
	red := (up && k.redUp) || (!up && !k.redUp)
	if k.kind == KindFlat {
		if k.dark {
			return color.RGBA{0xb4, 0xb4, 0xb9, 0xff}
		}
		return color.RGBA{0x6b, 0x6b, 0x73, 0xff}
	}
	switch {
	case k.muted && red && k.dark:
		return color.RGBA{0x9e, 0x85, 0x85, 0xff}
	case k.muted && red:
		return color.RGBA{0x9e, 0x7a, 0x7a, 0xff}
	case k.muted && k.dark:
		return color.RGBA{0x80, 0x99, 0x8a, 0xff}
	case k.muted:
		return color.RGBA{0x75, 0x8f, 0x80, 0xff}
	case red && k.dark:
		return color.RGBA{0xff, 0x5e, 0x57, 0xff}
	case red:
		return color.RGBA{0xe0, 0x2d, 0x33, 0xff}
	case k.dark:
		return color.RGBA{0x33, 0xd1, 0x78, 0xff}
	}
	return color.RGBA{0x14, 0xa1, 0x54, 0xff}
}

// renderBlank 生成 1×512 的全透明图:MyGO 会把图高缩放到 18pt,宽度约 0.04pt,
// 状态项因此只剩文字。
func renderBlank() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 1, blankHeight))
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// inGlyph 判断 18pt 网格坐标 (x,y) 是否落在图形内。
func inGlyph(x, y float64) bool {
	if math.Hypot(x-glyphDot[0], y-glyphDot[1]) <= glyphDotR {
		return true
	}
	// 折线:端点周围的隔离环内不画线,让红点(此处是实心点)与线之间留出缝隙。
	if math.Hypot(x-glyphDot[0], y-glyphDot[1]) > glyphRingR {
		for i := 0; i+1 < len(glyphLine); i++ {
			if distSeg(x, y, glyphLine[i], glyphLine[i+1]) <= glyphLineW/2 {
				return true
			}
		}
	}
	for _, d := range glyphDashes {
		if distSeg(x, y, [2]float64{d[0], glyphDashY}, [2]float64{d[1], glyphDashY}) <= glyphDashW/2 {
			return true
		}
	}
	return false
}

// renderGlyph 用超采样把品牌图形画进 36×36 位图并编码成 PNG。
func renderGlyph(k iconKey) []byte {
	c := color.RGBA{0, 0, 0, 0xff} // 模板图标只用 alpha 通道
	if k.kind != KindTemplate {
		c = arrowColor(k)
	}
	img := image.NewNRGBA(image.Rect(0, 0, iconSize, iconSize))
	ss := iconScale
	unit := gridPt / float64(iconSize*ss) // 每个子像素对应的 pt
	for y := 0; y < iconSize; y++ {
		for x := 0; x < iconSize; x++ {
			n := 0
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px := (float64(x*ss+sx) + 0.5) * unit
					py := (float64(y*ss+sy) + 0.5) * unit
					if inGlyph(px, py) {
						n++
					}
				}
			}
			if n == 0 {
				continue
			}
			a := uint8(math.Round(255 * float64(n) / float64(ss*ss)))
			img.SetNRGBA(x, y, color.NRGBA{c.R, c.G, c.B, a})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// distSeg 点到线段的距离。
func distSeg(x, y float64, a, b [2]float64) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	t := ((x-a[0])*dx + (y-a[1])*dy) / (dx*dx + dy*dy)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(x-(a[0]+t*dx), y-(a[1]+t*dy))
}
