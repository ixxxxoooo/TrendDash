package brand

import (
	"image"
	"math"
)

// 应用图标(1024 画布):深靛蓝圆角板 + 白色上行折线 + 红色端点 + 虚线「昨收基线」。
// 坐标与原型 TD.logo 的 SVG 完全一致;阴影(向下 14px,σ=14,黑 35%)烘焙进图标。

const appCanvas = 1024.0

var (
	appLine = [][2]float64{{236, 626}, {390, 486}, {498, 566}, {646, 382}, {772, 292}}
	appDot  = [2]float64{772, 292}
	// 虚线基线:圆角中心线的起止 x(y=735)。
	appDashes = [][2]float64{{273, 303}, {361, 391}, {449, 479}, {537, 567}, {625, 655}, {713, 743}}
)

const (
	appPlateX, appPlateW, appPlateR = 100.0, 824.0, 185.0
	appLineW                        = 56.0
	appDotR                         = 64.0
	appRingR                        = 76.0 // 端点周围的隔离环:折线在此断开
	appDashY, appDashW              = 735.0, 22.0
	appShadowDY, appShadowSigma     = 14.0, 14.0
	appShadowAlpha                  = 0.35
)

// 渐变与高光:底板 135° 线性渐变,顶部 330px 叠加白色高光。
var (
	appGradFrom = [3]float64{0x2A, 0x3C, 0x72}
	appGradTo   = [3]float64{0x0A, 0x11, 0x28}
	appDotColor = [3]float64{0xFF, 0x54, 0x68}
)

// inRoundRect 点是否在圆角矩形内(左上角 x0,y0,宽高 w,圆角 r)。
func inRoundRect(x, y, x0, y0, w, r float64) bool {
	cx := math.Max(x0+r, math.Min(x, x0+w-r))
	cy := math.Max(y0+r, math.Min(y, y0+w-r))
	return math.Hypot(x-cx, y-cy) <= r
}

// AppIcon 渲染 size×size 的应用图标(size 一般取 1024;测试可用更小的尺寸)。
func AppIcon(size int) *image.NRGBA {
	const ss = 4
	scale := float64(size) / appCanvas
	n := size * size
	// 艺术层(预乘)与底板覆盖率(用来生成阴影)。
	pr := make([]float32, n)
	pg := make([]float32, n)
	pb := make([]float32, n)
	pa := make([]float32, n)
	plate := make([]float32, n)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var sr, sg, sb, sa, sp float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px := (float64(x) + (float64(sx)+0.5)/ss) / scale
					py := (float64(y) + (float64(sy)+0.5)/ss) / scale
					if !inRoundRect(px, py, appPlateX, appPlateX, appPlateW, appPlateR) {
						continue
					}
					sp++
					r, g, b := appPixel(px, py)
					sr, sg, sb, sa = sr+r, sg+g, sb+b, sa+1
				}
			}
			i := y*size + x
			k := float64(ss * ss)
			pr[i], pg[i], pb[i], pa[i] = float32(sr/k), float32(sg/k), float32(sb/k), float32(sa/k)
			plate[i] = float32(sp / k)
		}
	}

	shadow := blurShadow(plate, size, appShadowSigma*scale, appShadowDY*scale)
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for i := 0; i < n; i++ {
		a := float64(pa[i])
		sh := float64(shadow[i]) * appShadowAlpha * (1 - a)
		oa := a + sh
		if oa <= 0 {
			continue
		}
		// 阴影是黑色,预乘后不贡献 RGB。
		img.Pix[i*4+0] = clamp8(float64(pr[i]) / oa)
		img.Pix[i*4+1] = clamp8(float64(pg[i]) / oa)
		img.Pix[i*4+2] = clamp8(float64(pb[i]) / oa)
		img.Pix[i*4+3] = clamp8(oa * 255)
	}
	return img
}

// appPixel 返回 1024 坐标 (x,y)(已确认在底板内)处的预乘颜色(0–255 量级,α=1)。
func appPixel(x, y float64) (r, g, b float64) {
	t := ((x - appPlateX) + (y - appPlateX)) / (2 * appPlateW)
	r = appGradFrom[0] + (appGradTo[0]-appGradFrom[0])*t
	g = appGradFrom[1] + (appGradTo[1]-appGradFrom[1])*t
	b = appGradFrom[2] + (appGradTo[2]-appGradFrom[2])*t
	over := func(c [3]float64, a float64) {
		r, g, b = r+(c[0]-r)*a, g+(c[1]-g)*a, b+(c[2]-b)*a
	}
	white := [3]float64{255, 255, 255}

	// 顶部高光。
	if y < appPlateX+330 {
		over(white, 0.14*(1-(y-appPlateX)/330))
	}
	// 虚线基线。
	for _, d := range appDashes {
		if distSeg(x, y, [2]float64{d[0], appDashY}, [2]float64{d[1], appDashY}) <= appDashW/2 {
			over(white, 0.3)
			break
		}
	}
	// 趋势线(起点 70% → 终点 100% 不透明),端点隔离环内不画。
	if math.Hypot(x-appDot[0], y-appDot[1]) > appRingR {
		for i := 0; i+1 < len(appLine); i++ {
			if distSeg(x, y, appLine[i], appLine[i+1]) <= appLineW/2 {
				u := math.Max(0, math.Min(1, (x-appLine[0][0])/(appLine[len(appLine)-1][0]-appLine[0][0])))
				over(white, 0.7+0.3*u)
				break
			}
		}
	}
	// 红色端点。
	if math.Hypot(x-appDot[0], y-appDot[1]) <= appDotR {
		over(appDotColor, 1)
	}
	return r, g, b
}

// blurShadow 把覆盖率图向下平移 dy 并做近似高斯模糊(三次盒式模糊),返回 0–1 的阴影强度。
func blurShadow(src []float32, size int, sigma, dy float64) []float32 {
	cur := make([]float32, len(src))
	shift := int(math.Round(dy))
	for y := 0; y < size; y++ {
		sy := y - shift
		if sy < 0 || sy >= size {
			continue
		}
		copy(cur[y*size:(y+1)*size], src[sy*size:(sy+1)*size])
	}
	w := int(math.Round(math.Sqrt(4*sigma*sigma + 1)))
	if w < 1 {
		return cur
	}
	tmp := make([]float32, len(src))
	for pass := 0; pass < 3; pass++ {
		boxBlurH(cur, tmp, size, w)
		boxBlurV(tmp, cur, size, w)
	}
	return cur
}

// boxBlurH 横向盒式模糊(窗口宽 w,图外按 0 处理)。
func boxBlurH(src, dst []float32, size, w int) {
	half := w / 2
	inv := 1 / float32(w)
	for y := 0; y < size; y++ {
		row := src[y*size : (y+1)*size]
		var sum float32
		for x := -half; x < w-half; x++ {
			if x >= 0 && x < size {
				sum += row[x]
			}
		}
		for x := 0; x < size; x++ {
			dst[y*size+x] = sum * inv
			if add := x + w - half; add < size {
				sum += row[add]
			}
			if sub := x - half; sub >= 0 {
				sum -= row[sub]
			}
		}
	}
}

// boxBlurV 纵向盒式模糊。
func boxBlurV(src, dst []float32, size, w int) {
	half := w / 2
	inv := 1 / float32(w)
	for x := 0; x < size; x++ {
		var sum float32
		for y := -half; y < w-half; y++ {
			if y >= 0 && y < size {
				sum += src[y*size+x]
			}
		}
		for y := 0; y < size; y++ {
			dst[y*size+x] = sum * inv
			if add := y + w - half; add < size {
				sum += src[add*size+x]
			}
			if sub := y - half; sub >= 0 {
				sum -= src[sub*size+x]
			}
		}
	}
}

func clamp8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}
