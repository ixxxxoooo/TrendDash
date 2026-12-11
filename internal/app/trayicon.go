package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 菜单栏图标:32x32 像素(16pt @2x)。方案 C 用按涨跌着色的实心箭头,
// 没有固定标的时用黑白模板折线图标(由系统按菜单栏明暗着色)。

const (
	iconSize  = 32
	iconScale = 4 // 超采样倍数,用来做抗锯齿
)

// iconKey 是图标缓存的键。
type iconKey struct {
	kind   int // 0 默认折线(模板) 1 上涨 2 下跌 3 平盘/无行情
	dark   bool
	redUp  bool
	muted  bool
	hasQte bool
}

var (
	iconMu    sync.Mutex
	iconCache = map[iconKey][]byte{}
)

// trendIcon 返回涨跌箭头图标的 PNG;empty 为真时返回默认折线模板图标(第二个返回值=是否模板)。
func trendIcon(empty bool, t data.Trend, has, redUp, stealth, dark bool) (png []byte, template bool) {
	k := iconKey{dark: dark, redUp: redUp, muted: stealth, hasQte: has}
	switch {
	case empty:
		k = iconKey{kind: 0}
	case !has:
		k.kind = 3
	case t == data.TrendUp:
		k.kind = 1
	case t == data.TrendDown:
		k.kind = 2
	default:
		k.kind = 3
	}
	iconMu.Lock()
	defer iconMu.Unlock()
	if b, ok := iconCache[k]; ok {
		return b, k.kind == 0
	}
	b := renderIcon(k)
	iconCache[k] = b
	return b, k.kind == 0
}

// arrowColor 取涨跌箭头颜色:与界面里的红/绿一致,深色菜单栏用亮一档,摸鱼模式降饱和。
func arrowColor(k iconKey) color.RGBA {
	up := k.kind == 1
	red := (up && k.redUp) || (!up && !k.redUp)
	switch k.kind {
	case 3:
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

// renderIcon 用超采样把图形画进 32x32 位图并编码成 PNG。
func renderIcon(k iconKey) []byte {
	big := iconSize * iconScale
	mask := make([]bool, big*big)
	fill := func(inside func(x, y float64) bool) {
		for py := 0; py < big; py++ {
			for px := 0; px < big; px++ {
				if inside((float64(px)+0.5)/iconScale, (float64(py)+0.5)/iconScale) {
					mask[py*big+px] = true
				}
			}
		}
	}
	switch k.kind {
	case 0:
		// 折线:从左下到右上的趋势线,带三个折点,线宽 2.6px。
		pts := [][2]float64{{4, 23}, {11, 15}, {17, 20}, {28, 8}}
		fill(func(x, y float64) bool {
			for i := 0; i+1 < len(pts); i++ {
				if distSeg(x, y, pts[i], pts[i+1]) <= 1.35 {
					return true
				}
			}
			return false
		})
	case 1: // 上涨:朝上的实心三角
		fill(func(x, y float64) bool {
			return inTriangle(x, y, [2]float64{16, 5}, [2]float64{28, 26}, [2]float64{4, 26})
		})
	case 2: // 下跌:朝下的实心三角
		fill(func(x, y float64) bool {
			return inTriangle(x, y, [2]float64{4, 6}, [2]float64{28, 6}, [2]float64{16, 27})
		})
	default: // 平盘 / 暂无行情:一条圆角横杠
		fill(func(x, y float64) bool { return distSeg(x, y, [2]float64{6, 16}, [2]float64{26, 16}) <= 2.4 })
	}

	c := arrowColor(k)
	if k.kind == 0 {
		c = color.RGBA{0, 0, 0, 0xff} // 模板图标只用 alpha 通道
	}
	img := image.NewNRGBA(image.Rect(0, 0, iconSize, iconSize))
	for y := 0; y < iconSize; y++ {
		for x := 0; x < iconSize; x++ {
			n := 0
			for sy := 0; sy < iconScale; sy++ {
				for sx := 0; sx < iconScale; sx++ {
					if mask[(y*iconScale+sy)*big+x*iconScale+sx] {
						n++
					}
				}
			}
			if n == 0 {
				continue
			}
			a := uint8(math.Round(255 * float64(n) / float64(iconScale*iconScale)))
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

// inTriangle 判断点是否在三角形内(含圆角:边缘向内收 0.8px 再外扩,简单近似为直接判断)。
func inTriangle(x, y float64, a, b, c [2]float64) bool {
	sign := func(p1, p2, p3 [2]float64) float64 {
		return (p1[0]-p3[0])*(p2[1]-p3[1]) - (p2[0]-p3[0])*(p1[1]-p3[1])
	}
	p := [2]float64{x, y}
	d1, d2, d3 := sign(p, a, b), sign(p, b, c), sign(p, c, a)
	neg := d1 < 0 || d2 < 0 || d3 < 0
	pos := d1 > 0 || d2 > 0 || d3 > 0
	return !(neg && pos)
}
