//go:build ignore

// genicon 生成应用图标 resources/icon.png(1024x1024):
// 蓝紫渐变圆角底板 + 上升的蜡烛柱 + 白色趋势折线。
//
// 用法:go run scripts/genicon/main.go
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const size = 1024

type pt struct{ x, y float64 }

// 折线顶点(1024 坐标系)。
var line = []pt{{250, 650}, {400, 520}, {510, 590}, {650, 420}, {785, 290}}

// distSeg 点到线段的距离。
func distSeg(p, a, b pt) float64 {
	dx, dy := b.x-a.x, b.y-a.y
	t := ((p.x-a.x)*dx + (p.y-a.y)*dy) / (dx*dx + dy*dy)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(p.x-(a.x+t*dx), p.y-(a.y+t*dy))
}

// inRoundRect 点是否在圆角矩形内(左上角 x0,y0,宽 w,高 h,圆角 r)。
func inRoundRect(p pt, x0, y0, w, h, r float64) bool {
	cx := math.Max(x0+r, math.Min(p.x, x0+w-r))
	cy := math.Max(y0+r, math.Min(p.y, y0+h-r))
	return math.Hypot(p.x-cx, p.y-cy) <= r
}

func main() {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	// 蜡烛柱:从左到右逐渐升高。
	type bar struct{ x, top float64 }
	bars := []bar{{300, 600}, {420, 540}, {540, 470}, {660, 390}, {780, 300}}
	const ss = 3
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var r, g, b, a float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					p := pt{float64(x) + (float64(sx)+0.5)/ss, float64(y) + (float64(sy)+0.5)/ss}
					if !inRoundRect(p, 100, 100, 824, 824, 190) {
						continue
					}
					// 渐变底:左上蓝 -> 右下紫。
					t := ((p.x - 100) + (p.y - 100)) / (2 * 824)
					cr := 0x4a + (0x9b-0x4a)*t
					cg := 0x7c + (0x5c-0x7c)*t
					cb := 0xff + (0xf6-0xff)*t
					// 蜡烛柱:半透明白。
					for _, br := range bars {
						if inRoundRect(p, br.x-30, br.top, 60, 770-br.top, 16) {
							cr, cg, cb = cr+(255-cr)*0.22, cg+(255-cg)*0.22, cb+(255-cb)*0.22
						}
					}
					// 趋势折线与端点圆。
					hit := math.Hypot(p.x-line[len(line)-1].x, p.y-line[len(line)-1].y) <= 54
					for i := 0; i+1 < len(line) && !hit; i++ {
						hit = distSeg(p, line[i], line[i+1]) <= 26
					}
					if hit {
						cr, cg, cb = 255, 255, 255
					}
					r, g, b, a = r+cr, g+cg, b+cb, a+1
				}
			}
			if a > 0 {
				n := float64(ss * ss)
				img.SetNRGBA(x, y, color.NRGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(255 * a / n)})
			}
		}
	}
	f, err := os.Create("resources/icon.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}
