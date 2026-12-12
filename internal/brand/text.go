package brand

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
)

// 菜单栏文字:托盘标题是系统绘制的纯文本,不能给局部文字着色。
// 所以文字模式把「价格 涨跌幅」画成一张位图作为托盘图标(非模板),标题置空。
// 规格与原型「菜单栏状态项」页一致:系统 SF 字体、13pt、Semibold(wght 600)、等宽数字,
// 图高 18pt(@2x = 36px),宽度随内容;颜色与界面里的红 / 绿一致,深色菜单栏用亮一档。

// Tone 一段文字的色调。
type Tone int

const (
	ToneNeutral Tone = iota // 菜单栏文字色(浅色栏黑、深色栏白)
	ToneUp                  // 上涨
	ToneDown                // 下跌
	ToneFlat                // 平盘 / 无数据
	ToneWarn                // 数据过期标记
)

// Seg 一段同色的文字。
type Seg struct {
	Text string
	Tone Tone
}

// TextStyle 画文字时用到的外部状态。
type TextStyle struct {
	RedUp, Stealth, Dark bool
	// MinWidth 画布最小宽度(像素);轮播时取池内最宽者,切换时状态项宽度不变。
	MinWidth int
}

const (
	textH      = 36   // 画布高度(像素,= 18pt @2x)
	textSize   = 26.0 // 13pt @2x
	textPad    = 2    // 左右留白(像素)
	textWght   = 600  // Semibold
	spaceEm    = 0.27
	arrowEm    = 0.62 // ▲▼ 三角宽度
	markEm     = 0.95 // ⚠︎ 标记宽度
	dashEm     = 0.55
	capHeight  = 0.71 // SF 数字高度(em),用来垂直居中
	cjkScale   = 0.92 // 汉字字体比数字略小,视觉上更协调
	maxAdvance = 4096
)

// ---- 字体 ----

var (
	fontOnce sync.Once
	latin    *font.Face   // SF(可变字体,已设到 Semibold)
	cjk      []*font.Face // 汉字回退链
	zeroAdv  float32      // 「0」的宽度,所有数字都用它(等宽数字)
)

// 系统字体位置;缺失时回退到下一项,全部缺失则只画拉丁字符。
var (
	latinFiles = []string{"/System/Library/Fonts/SFNS.ttf", "/System/Library/Fonts/HelveticaNeue.ttc"}
	cjkFiles   = []string{
		"/System/Library/Fonts/PingFang.ttc",
		"/System/Library/Fonts/Hiragino Sans GB.ttc",
		"/System/Library/Fonts/Supplemental/Hiragino Sans GB.ttc",
		"/System/Library/Fonts/STHeiti Medium.ttc",
		"/System/Library/Fonts/Supplemental/Songti.ttc",
	}
)

func loadFaces(path string) []*font.Face {
	// font.Resource 需要随机访问,整个读进内存(几 MB,只读一次)。
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	faces, err := font.ParseTTC(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return faces
}

func initFonts() {
	for _, p := range latinFiles {
		if faces := loadFaces(p); len(faces) > 0 {
			latin = faces[0]
			latin.SetVariations([]font.Variation{{Tag: ot.MustNewTag("wght"), Value: textWght}})
			break
		}
	}
	for _, p := range cjkFiles {
		if faces := loadFaces(p); len(faces) > 0 {
			// 多字重集合里尽量取偏粗的一个(通常靠后)。
			cjk = append(cjk, faces[min(len(faces)-1, 1)])
			break
		}
	}
	if latin != nil {
		if gid, ok := latin.NominalGlyph('0'); ok {
			zeroAdv = latin.HorizontalAdvance(gid)
		}
	}
}

// FontsAvailable 系统字体是否可用(不可用时调用方应回退为纯文本标题)。
func FontsAvailable() bool {
	fontOnce.Do(initFonts)
	return latin != nil
}

// HasCJK 汉字字体是否可用(名称标识需要)。
func HasCJK() bool {
	fontOnce.Do(initFonts)
	return len(cjk) > 0
}

// ---- 版面 ----

// item 一个待绘制的单元(字符或形状),x 是它在画布上的起点(像素)。
type item struct {
	r     rune
	face  *font.Face
	gid   font.GID
	scale float32 // 字体单位 → 像素
	x, w  float32
	tone  Tone
	shape bool
}

func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r) || r >= 0x3000 && r < 0x3100 || r >= 0xFF00
}

// layout 把若干段文字排成一行,返回绘制单元与总宽度(不含左右留白)。
func layout(segs []Seg) ([]item, float32) {
	fontOnce.Do(initFonts)
	var items []item
	var x float32
	for _, sg := range segs {
		for _, r := range sg.Text {
			it := item{r: r, tone: sg.Tone, x: x}
			switch {
			case r == ' ' || r == '\u2002' || r == '\u2007':
				it.w = spaceEm * textSize
				if r != ' ' {
					it.w = 0.5 * textSize
				}
				it.shape = true
			case r == '▲' || r == '▼' || r == '–':
				it.shape = true
				it.w = arrowEm * textSize
				if r == '–' {
					it.w = dashEm * textSize
				}
			case r == '⚠':
				it.shape = true
				it.w = markEm * textSize
			case r == '\uFE0E' || r == '\uFE0F':
				continue
			default:
				face, gid, scale := pick(r)
				if face == nil {
					it.shape = true // 找不到字形:按空格处理,不画
					it.w = spaceEm * textSize
					break
				}
				it.face, it.gid, it.scale = face, gid, scale
				adv := face.HorizontalAdvance(gid)
				if r >= '0' && r <= '9' && face == latin {
					adv = zeroAdv // 数字等宽:任何数字占同样宽度,价格跳动不会让宽度抖
				}
				it.w = adv * scale
			}
			items = append(items, it)
			x += it.w
		}
	}
	return items, x
}

// pick 选字体:数字与拉丁字符用 SF,汉字用回退链。
func pick(r rune) (*font.Face, font.GID, float32) {
	if latin != nil && !isCJK(r) {
		if gid, ok := latin.NominalGlyph(r); ok {
			return latin, gid, textSize / float32(latin.Upem())
		}
	}
	for _, f := range cjk {
		if gid, ok := f.NominalGlyph(r); ok {
			return f, gid, textSize * cjkScale / float32(f.Upem())
		}
	}
	return nil, 0, 0
}

// TextWidth 文字画布的宽度(像素,含左右留白);轮播时用来求池内最宽者。
func TextWidth(segs []Seg) int {
	_, w := layout(segs)
	return int(math.Ceil(float64(w))) + 2*textPad
}

// ---- 栅格化 ----

// canvas 一层覆盖率缓冲(有符号面积累加,font-rs 算法)。
type canvas struct {
	w, h int
	a    []float32
}

func newCanvas(w, h int) *canvas { return &canvas{w: w, h: h, a: make([]float32, w*h+2)} }

// line 累加一条线段对覆盖率的贡献(坐标为像素,y 向下)。
func (c *canvas) line(x0, y0, x1, y1 float32) {
	if y0 == y1 {
		return
	}
	dir := float32(1)
	if y0 > y1 {
		x0, y0, x1, y1 = x1, y1, x0, y0
		dir = -1
	}
	dxdy := (x1 - x0) / (y1 - y0)
	x := x0
	if y0 < 0 {
		x -= y0 * dxdy
	}
	yStart := int(math.Max(0, math.Floor(float64(y0))))
	yEnd := int(math.Min(float64(c.h), math.Ceil(float64(y1))))
	for y := yStart; y < yEnd; y++ {
		line := y * c.w
		dy := float32(math.Min(float64(y+1), float64(y1))) - float32(math.Max(float64(y), float64(y0)))
		xnext := x + dxdy*dy
		d := dy * dir
		xa, xb := x, xnext
		if xa > xb {
			xa, xb = xb, xa
		}
		xa = clampf(xa, 0, float32(c.w-2))
		xb = clampf(xb, 0, float32(c.w-1))
		x0f := float32(math.Floor(float64(xa)))
		x0i := int(x0f)
		x1c := float32(math.Ceil(float64(xb)))
		x1i := int(x1c)
		if x1i <= x0i+1 {
			xmf := 0.5*(xa+xb) - x0f
			c.a[line+x0i] += d - d*xmf
			c.a[line+x0i+1] += d * xmf
		} else {
			s := 1 / (xb - xa)
			x0fr := xa - x0f
			a0 := 0.5 * s * (1 - x0fr) * (1 - x0fr)
			x1fr := xb - x1c + 1
			am := 0.5 * s * x1fr * x1fr
			c.a[line+x0i] += d * a0
			if x1i == x0i+2 {
				c.a[line+x0i+1] += d * (1 - a0 - am)
			} else {
				a1 := s * (1.5 - x0fr)
				c.a[line+x0i+1] += d * (a1 - a0)
				for xi := x0i + 2; xi < x1i-1; xi++ {
					c.a[line+xi] += d * s
				}
				a2 := a1 + float32(x1i-x0i-3)*s
				c.a[line+x1i-1] += d * (1 - a2 - am)
			}
			c.a[line+x1i] += d * am
		}
		x = xnext
	}
}

func clampf(v, lo, hi float32) float32 {
	return float32(math.Max(float64(lo), math.Min(float64(hi), float64(v))))
}

// quad / cube 把贝塞尔曲线拆成线段。
func (c *canvas) quad(x0, y0, x1, y1, x2, y2 float32) {
	const n = 8
	px, py := x0, y0
	for i := 1; i <= n; i++ {
		t := float32(i) / n
		u := 1 - t
		x := u*u*x0 + 2*u*t*x1 + t*t*x2
		y := u*u*y0 + 2*u*t*y1 + t*t*y2
		c.line(px, py, x, y)
		px, py = x, y
	}
}

func (c *canvas) cube(x0, y0, x1, y1, x2, y2, x3, y3 float32) {
	const n = 10
	px, py := x0, y0
	for i := 1; i <= n; i++ {
		t := float32(i) / n
		u := 1 - t
		x := u*u*u*x0 + 3*u*u*t*x1 + 3*u*t*t*x2 + t*t*t*x3
		y := u*u*u*y0 + 3*u*u*t*y1 + 3*u*t*t*y2 + t*t*t*y3
		c.line(px, py, x, y)
		px, py = x, y
	}
}

// glyph 把一个字形描进缓冲;ox 是字形起点,baseline 是基线 y。
func (c *canvas) glyph(it item, ox, baseline float32) {
	out, ok := it.face.GlyphDataOutline(it.gid)
	if !ok {
		return
	}
	// 数字比 0 窄时在格子里居中。
	dx := float32(0)
	if it.r >= '0' && it.r <= '9' && it.face == latin {
		dx = (it.w - it.face.HorizontalAdvance(it.gid)*it.scale) / 2
	}
	tx := func(p ot.SegmentPoint) (float32, float32) { return ox + dx + p.X*it.scale, baseline - p.Y*it.scale }
	var cx, cy, sx, sy float32
	closeContour := func() {
		if cx != sx || cy != sy {
			c.line(cx, cy, sx, sy)
		}
	}
	for _, sg := range out.Segments {
		switch sg.Op {
		case ot.SegmentOpMoveTo:
			closeContour()
			cx, cy = tx(sg.Args[0])
			sx, sy = cx, cy
		case ot.SegmentOpLineTo:
			x, y := tx(sg.Args[0])
			c.line(cx, cy, x, y)
			cx, cy = x, y
		case ot.SegmentOpQuadTo:
			x1, y1 := tx(sg.Args[0])
			x, y := tx(sg.Args[1])
			c.quad(cx, cy, x1, y1, x, y)
			cx, cy = x, y
		case ot.SegmentOpCubeTo:
			x1, y1 := tx(sg.Args[0])
			x2, y2 := tx(sg.Args[1])
			x, y := tx(sg.Args[2])
			c.cube(cx, cy, x1, y1, x2, y2, x, y)
			cx, cy = x, y
		}
	}
	closeContour()
}

// poly 填充一个多边形(顶点顺序决定内外,与字形相同)。
func (c *canvas) poly(pts ...[2]float32) {
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		c.line(a[0], a[1], b[0], b[1])
	}
}

// coverage 把有符号面积累加成 0..1 的覆盖率(取绝对值并截断,合并重叠的轮廓)。
func (c *canvas) coverage() []float32 {
	out := make([]float32, c.w*c.h)
	for y := 0; y < c.h; y++ {
		var acc float32
		for x := 0; x < c.w; x++ {
			acc += c.a[y*c.w+x]
			v := float32(math.Abs(float64(acc)))
			if v > 1 {
				v = 1
			}
			out[y*c.w+x] = v
		}
	}
	return out
}

// shapeOf 画 ▲ ▼ – ⚠ 这几个自绘形状(字体里不一定有,自己画更稳)。
func (c *canvas) shapeOf(it item, baseline float32) {
	mid := baseline - float32(capHeight*textSize/2)
	switch it.r {
	case '▲', '▼':
		w := float32(0.56 * textSize)
		h := float32(0.5 * textSize)
		l := it.x + textPad + (it.w-w)/2
		if it.r == '▲' {
			c.poly([2]float32{l, mid + h/2}, [2]float32{l + w/2, mid - h/2}, [2]float32{l + w, mid + h/2})
		} else {
			c.poly([2]float32{l, mid - h/2}, [2]float32{l + w, mid - h/2}, [2]float32{l + w/2, mid + h/2})
		}
	case '–':
		w, t := float32(0.4*textSize), float32(0.1*textSize)
		l := it.x + textPad + (it.w-w)/2
		c.poly([2]float32{l, mid - t/2}, [2]float32{l + w, mid - t/2}, [2]float32{l + w, mid + t/2}, [2]float32{l, mid + t/2})
	case '⚠':
		w, h := float32(0.84*textSize), float32(0.74*textSize)
		l := it.x + textPad + (it.w-w)/2
		top := mid - h/2
		c.poly([2]float32{l + w/2, top}, [2]float32{l + w, top + h}, [2]float32{l, top + h})
	}
}

// ---- 颜色 ----

func toneColor(t Tone, st TextStyle) color.NRGBA {
	switch t {
	case ToneNeutral:
		if st.Dark {
			return color.NRGBA{255, 255, 255, 245}
		}
		return color.NRGBA{0, 0, 0, 217}
	case ToneWarn:
		if st.Dark {
			return color.NRGBA{0xff, 0x9f, 0x0a, 255}
		}
		return color.NRGBA{0xe6, 0x7e, 0x00, 255}
	}
	kind := KindFlat
	switch t {
	case ToneUp:
		kind = KindUp
	case ToneDown:
		kind = KindDown
	}
	c := arrowColor(iconKey{kind: kind, dark: st.Dark, redUp: st.RedUp, muted: st.Stealth})
	return color.NRGBA{c.R, c.G, c.B, 255}
}

// RenderText 把若干段文字画成托盘图标的 PNG(36px 高、非模板)。
func RenderText(segs []Seg, st TextStyle) []byte {
	items, textW := layout(segs)
	w := int(math.Ceil(float64(textW))) + 2*textPad
	w = max(w, st.MinWidth, 4)
	w = min(w, maxAdvance)
	// 基线:让数字的视觉中心落在画布正中。
	baseline := float32(textH)/2 + capHeight*textSize/2

	// 按色调分层绘制:每种色调一层覆盖率,再合成。
	layers := map[Tone]*canvas{}
	layer := func(t Tone) *canvas {
		if layers[t] == nil {
			layers[t] = newCanvas(w, textH)
		}
		return layers[t]
	}
	for _, it := range items {
		switch {
		case it.shape:
			if isShape(it.r) {
				layer(it.tone).shapeOf(it, baseline)
			}
		default:
			layer(it.tone).glyph(it, it.x+textPad, baseline)
		}
	}
	// 警示三角里挖一个「!」,不依赖字体。
	for _, it := range items {
		if it.r == '⚠' {
			mid := baseline - float32(capHeight*textSize/2)
			l := it.x + textPad + it.w/2
			bar := layer(it.tone)
			// 与三角形绕向相反(逆时针)的矩形,在同一层里抵消覆盖率,形成镂空的「!」。
			bw := float32(0.07 * textSize)
			rect := func(y0, y1 float32) {
				bar.poly([2]float32{l - bw, y0}, [2]float32{l - bw, y1}, [2]float32{l + bw, y1}, [2]float32{l + bw, y0})
			}
			rect(mid-float32(0.2*textSize), mid+float32(0.02*textSize))
			rect(mid+float32(0.1*textSize), mid+float32(0.22*textSize))
		}
	}

	img := image.NewNRGBA(image.Rect(0, 0, w, textH))
	for t, cv := range layers {
		col := toneColor(t, st)
		cov := cv.coverage()
		for i, a := range cov {
			if a <= 0.004 {
				continue
			}
			pa := a * float32(col.A) / 255
			o := i * 4
			// 叠在已有像素上(预乘 over),不同色调的字符互不重叠,这里只是保险。
			da := float32(img.Pix[o+3]) / 255
			outA := pa + da*(1-pa)
			if outA <= 0 {
				continue
			}
			mix := func(src, dst uint8) uint8 {
				v := (float32(src)*pa + float32(dst)*da*(1-pa)) / outA
				return uint8(math.Min(255, float64(v)+0.5))
			}
			img.Pix[o], img.Pix[o+1], img.Pix[o+2] = mix(col.R, img.Pix[o]), mix(col.G, img.Pix[o+1]), mix(col.B, img.Pix[o+2])
			img.Pix[o+3] = uint8(math.Min(255, float64(outA*255)+0.5))
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func isShape(r rune) bool { return r == '▲' || r == '▼' || r == '–' || r == '⚠' }

// SegsKey 把分段文字编码成可比较的字符串(内容与色调都参与),
// 用作「没变化就不重绘」的缓存键,也能用 ParseSegsKey 还原。
func SegsKey(segs []Seg) string {
	var b strings.Builder
	for _, sg := range segs {
		fmt.Fprintf(&b, "%d:%s\n", sg.Tone, sg.Text)
	}
	return b.String()
}

// ParseSegsKey 是 SegsKey 的逆运算。
func ParseSegsKey(key string) []Seg {
	var out []Seg
	for _, line := range strings.Split(key, "\n") {
		tone, text, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		n, _ := strconv.Atoi(tone)
		out = append(out, Seg{Text: text, Tone: Tone(n)})
	}
	return out
}
