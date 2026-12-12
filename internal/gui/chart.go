package gui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 图表绘制:移植自 ChartCanvas / MinuteChartContent / KLineChartContent / Sparkline。
// 全部用 Painter 自绘,系列内容变化时才整体重绘;鼠标悬停只重绘十字光标与提示框。

// chartGeometry 画布几何:价格区与(可选)成交量区,坐标为窗口 DIP。
type chartGeometry struct {
	price    ui.Rect
	volume   ui.Rect
	hasVol   bool
	insetL   float32
	insetR   float32
	axisBase float32
	mini     ui.Rect // K 线总览条(整段历史里当前窗口的位置),无则 H == 0
}

const (
	chartVolumeHeight  = 92
	chartXAxisHeight   = 18
	chartMinimapHeight = 11 // K 线总览条占用的高度(含上下留白)
)

// tipLine 悬停提示框的一行文字。
type tipLine struct {
	Text  string
	Color s.Color
}

// chartContent 是某一种图(分时 / K 线)的绘制与悬停语义。
type chartContent interface {
	hasVolume() bool
	insets() (left, right float32)
	// same 内容相同则无需重绘。
	same(other chartContent) bool
	draw(p *ui.Painter, g chartGeometry, pal chartPalette)
	// hoverIndex 横向位置占绘图区宽度的比例 → 悬停序号;无数据返回 false。
	hoverIndex(frac float32) (int, bool)
	// cursor 悬停序号对应的竖线 x 占比与光标点 y 占比(无光标点返回 false)。
	cursor(idx int) (x float32, y float32, hasY bool)
	// tooltip 悬停提示内容;nil 表示不显示。
	tooltip(idx int, pal chartPalette) []tipLine
}

// chartPalette 图表配色:涨跌色随偏好变化,其余为固定令牌。
type chartPalette struct {
	up, down s.Color
	text     s.Color
	grid     s.Color
	pane     s.Color
	warn     s.Color
	blue     s.Color
	purple   s.Color
	theme    *ui.Theme
}

func (pal chartPalette) trend(t data.Trend) s.Color {
	switch t {
	case data.TrendUp:
		return pal.up
	case data.TrendDown:
		return pal.down
	}
	return pal.text
}

// newPalette 按当前偏好与窗口主题生成图表配色。
func (m *Model) newPalette(p *ui.Painter) chartPalette {
	th := p.Theme()
	return chartPalette{
		up:     th.Resolve(m.UpColor.Peek()),
		down:   th.Resolve(m.DownColor.Peek()),
		text:   th.Resolve(colT2),
		grid:   s.LightDark(rgba(60, 60, 67, .18), rgba(235, 235, 245, .18)),
		pane:   s.LightDark(rgba(0, 0, 0, .025), rgba(255, 255, 255, .03)),
		warn:   th.Resolve(colWarn),
		blue:   th.Resolve(colAccent),
		purple: th.Resolve(colPurple),
		theme:  th,
	}
}

// ---------- 绘制工具 ----------

type textAlign int

const (
	alignLeft textAlign = iota
	alignCenter
	alignRight
)

var chartNumStyle = func(size float32) s.Attr { return s.Of(s.FontSize(size), tnum, s.NoWrap(true)) }

// drawText 在锚点处绘制一行文字;centerY 为真时垂直居中于 y,否则 y 为文字顶部。
func drawText(p *ui.Painter, str string, x, y float32, align textAlign, color s.Color, size float32, centerY bool) {
	l := p.ShapeText(str, chartNumStyle(size), 0)
	w, h := l.Width, l.Height
	switch align {
	case alignRight:
		x -= w
	case alignCenter:
		x -= w / 2
	}
	if centerY {
		y -= h / 2
	}
	p.Text(l, x, y, color)
}

// hline / vline 画 1px 对齐的线。
func drawLine(p *ui.Painter, x0, y0, x1, y1, w float32, c s.Color) { p.Line(x0, y0, x1, y1, w, c) }

// dashedH 画水平虚线(昨收中轴 / 迷你图基线)。
func dashedH(p *ui.Painter, x0, x1, y, w float32, dash, gap float32, c s.Color) {
	path := (&ui.Path{}).MoveTo(x0, y).LineTo(x1, y)
	p.StrokePath(path.Cap(ui.ButtCap).Dash(0, dash, gap), w, c)
}

// niceTicks 取 count 个「好看」的纵轴刻度(1/2/5 × 10^n 步长)。
func niceTicks(lo, hi float64, count int) []float64 {
	if hi <= lo || count <= 0 {
		return []float64{lo}
	}
	raw := (hi - lo) / float64(count)
	mag := math.Pow(10, math.Floor(math.Log10(raw)))
	step := raw
	for _, k := range []float64{1, 2, 5, 10} {
		if k*mag >= raw {
			step = k * mag
			break
		}
	}
	var ticks []float64
	for v := math.Ceil(lo/step) * step; v <= hi+step*1e-9; v += step {
		ticks = append(ticks, v)
	}
	return ticks
}

// minuteRange 分时价格范围:以昨收为中轴对称,保证中轴线居中。
func minuteRange(prevClose float64, prices []float64) (lo, hi float64) {
	maxDev := prevClose * 0.003
	for _, v := range prices {
		if d := math.Abs(v - prevClose); d > maxDev {
			maxDev = d
		}
	}
	return prevClose - maxDev*1.08, prevClose + maxDev*1.08
}

// seriesTrend 分时末价相对昨收的方向。
func seriesTrend(se *data.MinuteSeries) data.Trend {
	if se == nil {
		return data.TrendFlat
	}
	last, ok := se.LastPrice()
	if !ok {
		return data.TrendFlat
	}
	return trendOfDiff(last-se.PrevClose, 1e-9)
}

func trendOfDiff(d, eps float64) data.Trend {
	switch {
	case d > eps:
		return data.TrendUp
	case d < -eps:
		return data.TrendDown
	}
	return data.TrendFlat
}

// ---------- 迷你走势线 ----------

// drawSparkline 用 Painter 手绘迷你分时线:基线(昨收)+ 渐变面积 + 价格线 + 末点。
func drawSparkline(p *ui.Painter, r ui.Rect, se *data.MinuteSeries, pal chartPalette, lineWidth float32, baseline, fill bool) {
	base := pal.text.Alpha(.45)
	if se == nil || len(se.Bars) < 2 {
		dashedH(p, r.X, r.X+r.W, r.Y+r.H/2, .6, 2, 3, base)
		return
	}
	prices := make([]float64, len(se.Bars))
	for i, b := range se.Bars {
		prices[i] = b.Price
	}
	lo, hi := minuteRange(se.PrevClose, prices)
	span := math.Max(hi-lo, 1e-6)
	total := float32(se.AxisOrDefault().Total())
	if total <= 0 {
		total = 240
	}
	yOf := func(v float64) float32 { return r.Y + r.H*(1-float32((v-lo)/span)) }
	color := pal.trend(seriesTrend(se))
	if color == pal.text {
		color = pal.text
	}
	pts := make([][2]float32, len(se.Bars))
	for i, b := range se.Bars {
		pts[i] = [2]float32{r.X + r.W*float32(b.Index)/total, yOf(b.Price)}
	}
	if baseline {
		dashedH(p, r.X, r.X+r.W, yOf(se.PrevClose), .6, 2, 3, base)
	}
	if fill {
		area := &ui.Path{}
		area.MoveTo(pts[0][0], r.Y+r.H)
		for _, pt := range pts {
			area.LineTo(pt[0], pt[1])
		}
		area.LineTo(pts[len(pts)-1][0], r.Y+r.H).Close()
		p.FillPathGradient(area, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: color.Alpha(.28), At: 0}, {Color: color.Alpha(0), At: 1},
		}})
	}
	p.StrokePolyline(pts, lineWidth, color)
	last := pts[len(pts)-1]
	p.FillPath((&ui.Path{}).Circle(last[0], last[1], 2), color)
}

// ---------- 分时图 ----------

type minuteChart struct {
	series data.MinuteSeries
	// redUp/stealth 参与比较:偏好变化需要重绘。
	redUp, stealth bool
}

func (c *minuteChart) hasVolume() bool {
	for _, b := range c.series.Bars {
		if b.Volume > 0 {
			return true
		}
	}
	return false
}

func (c *minuteChart) insets() (float32, float32) { return 62, 54 }

func (c *minuteChart) same(o chartContent) bool {
	x, ok := o.(*minuteChart)
	if !ok || x.redUp != c.redUp || x.stealth != c.stealth {
		return false
	}
	a, b := c.series, x.series
	if a.Symbol != b.Symbol || a.PrevClose != b.PrevClose || len(a.Bars) != len(b.Bars) || a.Date != b.Date || a.Axis.Total() != b.Axis.Total() {
		return false
	}
	if len(a.Bars) == 0 {
		return true
	}
	return a.Bars[len(a.Bars)-1] == b.Bars[len(b.Bars)-1] ||
		(a.Bars[len(a.Bars)-1].Index == b.Bars[len(b.Bars)-1].Index && a.Bars[len(a.Bars)-1].Price == b.Bars[len(b.Bars)-1].Price &&
			a.Bars[len(a.Bars)-1].Volume == b.Bars[len(b.Bars)-1].Volume)
}

func (c *minuteChart) prices() []float64 {
	out := make([]float64, len(c.series.Bars))
	for i, b := range c.series.Bars {
		out[i] = b.Price
	}
	return out
}

func (c *minuteChart) axisTotal() float32 {
	t := c.series.AxisOrDefault().Total()
	if t <= 0 {
		return 240
	}
	return float32(t)
}

func (c *minuteChart) xPos(idx int, r ui.Rect) float32 { return r.X + r.W*float32(idx)/c.axisTotal() }

func (c *minuteChart) draw(p *ui.Painter, g chartGeometry, pal chartPalette) {
	c.drawPrice(p, g.price, pal)
	if g.hasVol {
		c.drawVolume(p, g.volume, pal)
	}
}

func paneBackground(p *ui.Painter, r ui.Rect, pal chartPalette) { p.Fill(r, pal.pane, 6) }

func (c *minuteChart) drawPrice(p *ui.Painter, r ui.Rect, pal chartPalette) {
	se := c.series
	prev := se.PrevClose
	lo, hi := minuteRange(prev, c.prices())
	span := math.Max(hi-lo, 1e-9)
	dev := (hi - prev) / 1.08
	decimals := se.Decimals()
	yOf := func(v float64) float32 { return r.Y + r.H*(1-float32((v-lo)/span)) }
	axis := se.AxisOrDefault()

	paneBackground(p, r, pal)
	for _, i := range axis.TickIndices() {
		x := float32(math.Round(float64(c.xPos(i, r)))) + .5
		drawLine(p, x, r.Y, x, r.Y+r.H, .5, pal.grid)
		al := alignCenter
		if i == axis.Total() {
			al = alignRight
		}
		drawText(p, axis.TickLabel(i), x, r.Y+r.H+3, al, pal.text, 10, false)
	}
	for k := -2; k <= 2; k++ {
		v := prev + dev*float64(k)/2
		yy := float32(math.Round(float64(yOf(v)))) + .5
		drawLine(p, r.X, yy, r.X+r.W, yy, .5, pal.grid)
		drawText(p, fmtPrice(v, decimals), r.X-6, yy, alignRight, pal.trend(trendOfDiff(v-prev, 1e-9)), 10, true)
		if prev > 0 {
			pct := (v - prev) / prev * 100
			drawText(p, fmtPercent(pct), r.X+r.W+6, yy, alignLeft, pal.trend(trendOfDiff(pct, 1e-9)), 10, true)
		}
	}
	if len(se.Bars) == 0 {
		return
	}
	line := pal.trend(seriesTrend(&se))
	pts := make([][2]float32, len(se.Bars))
	for i, b := range se.Bars {
		pts[i] = [2]float32{c.xPos(b.Index, r), yOf(b.Price)}
	}
	// 面积渐变
	area := &ui.Path{}
	area.MoveTo(pts[0][0], r.Y+r.H)
	for _, pt := range pts {
		area.LineTo(pt[0], pt[1])
	}
	area.LineTo(pts[len(pts)-1][0], r.Y+r.H).Close()
	p.FillPathGradient(area, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: line.Alpha(.30), At: 0}, {Color: line.Alpha(.02), At: 1},
	}})
	// 昨收虚线
	dashedH(p, r.X, r.X+r.W, yOf(prev), 1, 4, 3, pal.text.Alpha(.7))
	// 均价线
	var avg [][2]float32
	for _, b := range se.Bars {
		if b.AvgPrice == nil {
			continue
		}
		avg = append(avg, [2]float32{c.xPos(b.Index, r), yOf(*b.AvgPrice)})
	}
	if len(avg) > 1 {
		p.StrokePolyline(avg, 1, pal.warn)
	}
	p.StrokePolyline(pts, 1.6, line)
}

func (c *minuteChart) drawVolume(p *ui.Painter, r ui.Rect, pal chartPalette) {
	bars := c.series.Bars
	paneBackground(p, r, pal)
	for _, i := range c.series.AxisOrDefault().TickIndices() {
		x := float32(math.Round(float64(c.xPos(i, r)))) + .5
		drawLine(p, x, r.Y, x, r.Y+r.H, .5, pal.grid)
	}
	maxV := 1.0
	for _, b := range bars {
		maxV = math.Max(maxV, b.Volume)
	}
	scale := r.H / float32(maxV*1.1)
	drawText(p, fmtVolume(maxV), r.X-6, r.Y+r.H*0.09, alignRight, pal.text, 9, true)
	width := float32(math.Max(1.5, float64(r.W/c.axisTotal())*0.8))
	for i, b := range bars {
		up := b.Price >= c.series.PrevClose
		if i > 0 {
			up = b.Price >= bars[i-1].Price
		}
		h := float32(b.Volume) * scale
		col := pal.down
		if up {
			col = pal.up
		}
		p.Fill(ui.Rect{X: c.xPos(b.Index, r) - width/2, Y: r.Y + r.H - h, W: width, H: h}, col, 0)
	}
}

func (c *minuteChart) barAt(idx int) (data.MinuteBar, bool) {
	var out data.MinuteBar
	found := false
	for _, b := range c.series.Bars {
		if b.Index <= idx {
			out, found = b, true
		} else {
			break
		}
	}
	return out, found
}

func (c *minuteChart) hoverIndex(f float32) (int, bool) {
	h := int(math.Round(float64(f * c.axisTotal())))
	b, ok := c.barAt(h)
	return b.Index, ok
}

func (c *minuteChart) cursor(idx int) (float32, float32, bool) {
	x := float32(idx) / c.axisTotal()
	b, ok := c.barAt(idx)
	if !ok {
		return x, 0, false
	}
	lo, hi := minuteRange(c.series.PrevClose, c.prices())
	return x, 1 - float32((b.Price-lo)/math.Max(hi-lo, 1e-9)), true
}

func (c *minuteChart) tooltip(idx int, pal chartPalette) []tipLine {
	b, ok := c.barAt(idx)
	if !ok {
		return nil
	}
	prev := c.series.PrevClose
	pct := 0.0
	if prev > 0 {
		pct = (b.Price - prev) / prev * 100
	}
	d := c.series.Decimals()
	lines := []tipLine{
		{c.series.AxisOrDefault().Label(b.Index), pal.text},
		{fmtPrice(b.Price, d) + "  " + fmtPercent(pct), pal.trend(trendOfDiff(b.Price-prev, 1e-9))},
	}
	if b.AvgPrice != nil {
		lines = append(lines, tipLine{"均 " + fmtPrice(*b.AvgPrice, d), pal.warn})
	}
	return append(lines, tipLine{"量 " + fmtVolume(b.Volume), pal.text})
}

// ---------- K 线图 ----------

// klineWindow 展示窗口:最近 N 根及其均线(均线与 bars 等长,NaN 表示无值)。
type klineWindow struct {
	bars []data.KLineBar
	mas  [3][]float64
}

type klineChart struct {
	win            klineWindow
	ind            core.KIndicator // 副图 / 叠加指标
	ix             indicatorSet    // 与 win.bars 对齐的指标窗口
	period         data.KLinePeriod
	decimals       int
	redUp, stealth bool
	start, total   int // 可见区在完整序列里的起点与总根数(总览条与「距最新」使用)
	all            []data.KLineBar
	allMA          [4][]float64 // MA5/10/20/60,全长
	sym            data.Symbol
}

var klineMAPeriods = [3]int{5, 10, 20}
var klineMATooltip = [4]int{5, 10, 20, 60}

// newKLineChart 按视图窗口取可见的那几根,并计算 MA5/10/20(从完整序列算,翻到哪里均线都连续)。
func newKLineChart(se data.KLineSeries, view klineView, ind core.KIndicator, redUp, stealth bool) *klineChart {
	n := len(se.Bars)
	start, end := view.window(n)
	w := klineWindow{bars: se.Bars[start:end]}
	for i, period := range klineMAPeriods {
		w.mas[i] = se.MovingAverage(period)[start:end]
	}
	dec := se.Decimals
	if dec <= 0 {
		dec = se.Symbol.Kind().Decimals()
	}
	kc := &klineChart{
		win: w, ind: ind, period: se.Period, decimals: dec, redUp: redUp, stealth: stealth,
		start: start, total: n, all: se.Bars, sym: se.Symbol,
	}
	for i, period := range klineMATooltip {
		kc.allMA[i] = se.MovingAverage(period)
	}
	if ind != core.KIndVolume {
		kc.ix = computeIndicators(se.Bars).slice(start, end)
	}
	return kc
}

// minimapHeight K 线底部为总览条预留的高度。
func (c *klineChart) minimapHeight() float32 { return chartMinimapHeight }

func (c *klineChart) hasVolume() bool {
	switch c.ind {
	case core.KIndMACD, core.KIndKDJ, core.KIndRSI:
		return len(c.win.bars) > 0 // 指标副图不依赖成交量
	}
	for _, b := range c.win.bars {
		if b.Volume > 0 {
			return true
		}
	}
	return false
}

func (c *klineChart) insets() (float32, float32) { return 62, 30 }

func (c *klineChart) same(o chartContent) bool {
	x, ok := o.(*klineChart)
	if !ok || x.period != c.period || x.ind != c.ind || x.decimals != c.decimals || x.redUp != c.redUp || x.stealth != c.stealth ||
		x.start != c.start || x.total != c.total || len(x.win.bars) != len(c.win.bars) {
		return false
	}
	if len(c.win.bars) == 0 {
		return true
	}
	n := len(c.win.bars)
	return c.win.bars[0] == x.win.bars[0] && c.win.bars[n-1] == x.win.bars[n-1]
}

// fraction 横轴域 -1...count,第 i 根位于 (i+1)/(count+1)。
func (c *klineChart) fraction(i int) float32 { return float32(i+1) / float32(len(c.win.bars)+1) }

func (c *klineChart) domain() (lo, hi float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	for _, b := range c.win.bars {
		lo, hi = math.Min(lo, b.Low), math.Max(hi, b.High)
	}
	lines := c.win.mas[:]
	if c.ind == core.KIndBOLL {
		lines = append(append([][]float64{}, lines...), c.ix.bollU, c.ix.bollL)
	}
	for _, ma := range lines {
		for _, v := range ma {
			if !math.IsNaN(v) {
				lo, hi = math.Min(lo, v), math.Max(hi, v)
			}
		}
	}
	if math.IsInf(lo, 1) {
		return 0, 1
	}
	pad := math.Max((hi-lo)*0.06, 1e-6)
	return lo - pad, hi + pad
}

// klineTickIndices 横轴刻度:首尾及中间均分共 5 档。
func klineTickIndices(count int) []int {
	if count <= 1 {
		return []int{0}
	}
	out := make([]int, 5)
	for i := range out {
		out[i] = int(math.Round(float64(count-1) * float64(i) / 4))
	}
	return out
}

// klineDateLabel 月 K 显示 yy-MM,日/周 K 显示 yy-MM-dd,分钟 K 显示 MM-dd HH:mm。
func klineDateLabel(date string, period data.KLinePeriod) string {
	if period.IsMinute() && len(date) >= 16 {
		return date[5:16]
	}
	short := date
	if len(date) >= 10 {
		short = date[2:]
	}
	if period == data.PeriodMonth && len(short) >= 5 {
		return short[:5]
	}
	return short
}

func (c *klineChart) draw(p *ui.Painter, g chartGeometry, pal chartPalette) {
	c.drawPrice(p, g.price, pal)
	if g.hasVol {
		switch c.ind {
		case core.KIndMACD, core.KIndKDJ, core.KIndRSI:
			c.drawIndicator(p, g.volume, pal)
		default:
			c.drawVolume(p, g.volume, pal)
		}
	}
	c.drawMinimap(p, g.mini, pal)
}

// drawMinimap 总览条:整段历史是一条轨道,当前窗口是其中的一段滑块。
// 贴着最新时滑块为灰色,翻到更早的历史后变强调色,一眼能看出「现在看的不是最新」。
func (c *klineChart) drawMinimap(p *ui.Painter, r ui.Rect, pal chartPalette) {
	if r.H <= 0 || c.total <= 0 || len(c.win.bars) == 0 {
		return
	}
	p.Fill(r, pal.grid, r.H/2)
	x := r.X + r.W*float32(c.start)/float32(c.total)
	w := float32(math.Max(float64(r.W*float32(len(c.win.bars))/float32(c.total)), 12))
	col := pal.text.Alpha(.55)
	if c.start+len(c.win.bars) < c.total {
		col = pal.blue
	}
	p.Fill(ui.Rect{X: float32(math.Min(float64(x), float64(r.X+r.W-w))), Y: r.Y, W: w, H: r.H}, col, r.H/2)
}

func (c *klineChart) drawGrid(p *ui.Painter, r ui.Rect, pal chartPalette) {
	paneBackground(p, r, pal)
	for _, i := range klineTickIndices(len(c.win.bars)) {
		x := float32(math.Round(float64(r.X+r.W*c.fraction(i)))) + .5
		drawLine(p, x, r.Y, x, r.Y+r.H, .5, pal.grid)
	}
}

func (c *klineChart) drawPrice(p *ui.Painter, r ui.Rect, pal chartPalette) {
	bars := c.win.bars
	if len(bars) == 0 {
		return
	}
	lo, hi := c.domain()
	span := math.Max(hi-lo, 1e-9)
	yOf := func(v float64) float32 { return r.Y + r.H*(1-float32((v-lo)/span)) }
	xOf := func(i int) float32 { return r.X + r.W*c.fraction(i) }
	c.drawGrid(p, r, pal)
	for _, i := range klineTickIndices(len(bars)) {
		drawText(p, klineDateLabel(bars[i].Date, c.period), xOf(i), r.Y+r.H+3, alignCenter, pal.text, 10, false)
	}
	for _, v := range niceTicks(lo, hi, 4) {
		yy := float32(math.Round(float64(yOf(v)))) + .5
		drawLine(p, r.X, yy, r.X+r.W, yy, .5, pal.grid)
		drawText(p, fmtPrice(v, c.decimals), r.X-6, yy, alignRight, pal.text, 10, true)
	}
	step := r.W / float32(len(bars)+1)
	dense := step < 1.6
	bodyW := float32(math.Max(1.5, float64(step)*0.65))
	pad := (hi - lo) * 0.06
	if dense {
		var seg [][2]float32
		for i, b := range bars {
			seg = append(seg, [2]float32{xOf(i), yOf(b.Close)})
		}
		lc := pal.down
		if bars[len(bars)-1].Close >= bars[0].Close {
			lc = pal.up
		}
		area := &ui.Path{}
		area.MoveTo(seg[0][0], r.Y+r.H)
		for _, pt := range seg {
			area.LineTo(pt[0], pt[1])
		}
		area.LineTo(seg[len(seg)-1][0], r.Y+r.H).Close()
		p.FillPathGradient(area, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: lc.Alpha(.25), At: 0}, {Color: lc.Alpha(.02), At: 1},
		}})
		p.StrokePolyline(seg, 1.2, lc)
		return
	}
	for i, b := range bars {
		col := pal.down
		if b.IsUp() {
			col = pal.up
		}
		cx := xOf(i)
		p.StrokePolyline([][2]float32{{cx, yOf(b.High)}, {cx, yOf(b.Low)}}, 1, col)
		closeP := b.Close
		if b.Open == b.Close {
			closeP = b.Close + pad*0.02
		}
		top, bottom := yOf(math.Max(b.Open, closeP)), yOf(math.Min(b.Open, closeP))
		p.Fill(ui.Rect{X: cx - bodyW/2, Y: top, W: bodyW, H: float32(math.Max(float64(bottom-top), 1))}, col, 0)
	}
	cols := [3]s.Color{pal.warn, pal.blue, pal.purple}
	for k, ma := range c.win.mas {
		strokeSeries(p, ma, xOf, yOf, cols[k])
	}
	if c.ind == core.KIndBOLL {
		strokeSeries(p, c.ix.bollU, xOf, yOf, pal.text.Alpha(.7))
		strokeSeries(p, c.ix.bollM, xOf, yOf, pal.text.Alpha(.45))
		strokeSeries(p, c.ix.bollL, xOf, yOf, pal.text.Alpha(.7))
		drawText(p, "BOLL(20,2)", r.X+4, r.Y+2, alignLeft, pal.text, 9, false)
	}
}

// strokeSeries 把一条指标线(NaN 处断开)画成折线。
func strokeSeries(p *ui.Painter, vals []float64, xOf func(int) float32, yOf func(float64) float32, col s.Color) {
	var seg [][2]float32
	flush := func() {
		if len(seg) > 1 {
			p.StrokePolyline(seg, 1, col)
		}
		seg = seg[:0]
	}
	for i, v := range vals {
		if math.IsNaN(v) {
			flush()
			continue
		}
		seg = append(seg, [2]float32{xOf(i), yOf(v)})
	}
	flush()
}

// drawIndicator 副图:MACD / KDJ / RSI。
func (c *klineChart) drawIndicator(p *ui.Painter, r ui.Rect, pal chartPalette) {
	bars := c.win.bars
	if len(bars) == 0 {
		return
	}
	c.drawGrid(p, r, pal)
	xOf := func(i int) float32 { return r.X + r.W*c.fraction(i) }
	// 取各指标的纵轴范围。
	var series [][]float64
	var cols []s.Color
	var label string
	lo, hi := math.Inf(1), math.Inf(-1)
	scan := func(vs ...[]float64) {
		for _, a := range vs {
			for _, v := range a {
				if !math.IsNaN(v) {
					lo, hi = math.Min(lo, v), math.Max(hi, v)
				}
			}
		}
	}
	switch c.ind {
	case core.KIndMACD:
		series, cols, label = [][]float64{c.ix.dif, c.ix.dea}, []s.Color{pal.warn, pal.blue}, "MACD(12,26,9)"
		scan(c.ix.dif, c.ix.dea, c.ix.hist)
		m := math.Max(math.Abs(lo), math.Abs(hi))
		lo, hi = -m, m // 零轴居中
	case core.KIndKDJ:
		series, cols, label = [][]float64{c.ix.k, c.ix.d, c.ix.j}, []s.Color{pal.warn, pal.blue, pal.purple}, "KDJ(9,3,3)"
		scan(c.ix.k, c.ix.d, c.ix.j)
		lo, hi = math.Min(lo, 0), math.Max(hi, 100)
	default:
		series, cols, label = [][]float64{c.ix.rsi}, []s.Color{pal.warn}, "RSI(14)"
		lo, hi = 0, 100
	}
	if math.IsInf(lo, 1) || hi-lo < 1e-9 {
		lo, hi = -1, 1
	}
	span := hi - lo
	yOf := func(v float64) float32 { return r.Y + r.H*(1-float32((v-lo)/span)) }
	ref := func(v float64) {
		drawLine(p, r.X, yOf(v), r.X+r.W, yOf(v), .5, pal.grid)
		drawText(p, fmtPrice(v, 2), r.X-6, yOf(v), alignRight, pal.text, 9, true)
	}
	switch c.ind {
	case core.KIndMACD:
		ref(0)
		bodyW := float32(math.Max(1.5, float64(r.W/float32(len(bars)+1))*0.65))
		for i, h := range c.ix.hist {
			col := pal.down
			if h >= 0 {
				col = pal.up
			}
			y0, y1 := yOf(0), yOf(h)
			top, hgt := math.Min(float64(y0), float64(y1)), math.Abs(float64(y1-y0))
			p.Fill(ui.Rect{X: xOf(i) - bodyW/2, Y: float32(top), W: bodyW, H: float32(math.Max(hgt, 1))}, col, 0)
		}
	case core.KIndRSI:
		ref(30)
		ref(70)
	case core.KIndKDJ:
		ref(20)
		ref(80)
	}
	for k, a := range series {
		strokeSeries(p, a, xOf, yOf, cols[k])
	}
	drawText(p, label, r.X+4, r.Y+2, alignLeft, pal.text, 9, false)
}

func (c *klineChart) drawVolume(p *ui.Painter, r ui.Rect, pal chartPalette) {
	bars := c.win.bars
	if len(bars) == 0 {
		return
	}
	c.drawGrid(p, r, pal)
	maxV := 1.0
	for _, b := range bars {
		maxV = math.Max(maxV, b.Volume)
	}
	scale := r.H / float32(maxV*1.1)
	drawText(p, fmtVolume(maxV), r.X-6, r.Y+r.H*0.09, alignRight, pal.text, 9, true)
	bodyW := float32(math.Max(1.5, float64(r.W/float32(len(bars)+1))*0.65))
	for i, b := range bars {
		h := float32(b.Volume) * scale
		col := pal.down
		if b.IsUp() {
			col = pal.up
		}
		p.Fill(ui.Rect{X: r.X + r.W*c.fraction(i) - bodyW/2, Y: r.Y + r.H - h, W: bodyW, H: h}, col, 0)
	}
}

func (c *klineChart) hoverIndex(f float32) (int, bool) {
	n := len(c.win.bars)
	if n == 0 {
		return 0, false
	}
	i := int(math.Round(float64(f*float32(n+1) - 1)))
	return min(max(i, 0), n-1), true
}

func (c *klineChart) cursor(idx int) (float32, float32, bool) { return c.fraction(idx), 0, false }

// tooltip K 线用 Overlay 悬浮窗;此处不画内置提示框。
func (c *klineChart) tooltip(int, chartPalette) []tipLine { return nil }

// klineTip 为 Overlay 生成 K 线悬浮窗文本。
func (c *klineChart) klineTip(visIdx int, pal chartPalette) []tipLine {
	return klineTipLines(klineTipPayload{
		Sym: c.sym, Period: c.period, All: c.all, MA: c.allMA,
		VisStart: c.start, VisIdx: visIdx, Decimals: c.decimals,
	}, pal)
}

// ---------- 图表宿主 ----------

// geometry 由画布矩形与内容计算价格区 / 成交量区。
func geometryFor(r ui.Rect, c chartContent) chartGeometry {
	l, rr := c.insets()
	x, w := r.X+l, float32(math.Max(float64(r.W-l-rr), 1))
	g := chartGeometry{insetL: l, insetR: rr}
	var mh float32
	if mc, ok := c.(interface{ minimapHeight() float32 }); ok {
		mh = mc.minimapHeight()
		g.mini = ui.Rect{X: x, Y: r.Y + r.H - mh + 4, W: w, H: 5}
	}
	if c.hasVolume() {
		volTop := r.H - chartVolumeHeight - mh
		g.price = ui.Rect{X: x, Y: r.Y + 2, W: w, H: float32(math.Max(float64(volTop-chartXAxisHeight-6), 1))}
		g.volume = ui.Rect{X: x, Y: r.Y + volTop, W: w, H: chartVolumeHeight - 2}
		g.hasVol = true
		return g
	}
	g.price = ui.Rect{X: x, Y: r.Y + 2, W: w, H: float32(math.Max(float64(r.H-chartXAxisHeight-4-mh), 1))}
	return g
}

// chartNav 图表的平移 / 缩放手势(只有 K 线用)。nil 表示这张图不可平移缩放。
type chartNav struct {
	// enabled 当前是否启用手势(分时图下关闭)。
	enabled func() bool
	// begin 按下:onMap 为 true 表示按在底部总览条上(拖动时按整段历史的比例移动)。
	begin func(onMap bool)
	// drag 按住拖动:相对按下点的累计横向位移 dx(DIP)与绘图区宽度。
	drag func(dx, plotW float32)
	// scroll 横向滚动(触控板双指左右划 / Shift+滚轮)。
	scroll func(dx, plotW float32)
	// zoom 缩放:factor > 1 缩小(看更多根),< 1 放大;anchor 为光标在绘图区的横向占比。
	zoom func(factor float64, anchor float32)
	// reset 双击:回到最新并恢复默认一屏根数。
	reset func()
}

// chartHoverAt 支持竞价区等非均匀横轴的悬停命中。
type chartHoverAt interface {
	chartContent
	hoverAt(x, y float32, g chartGeometry) (idx int, ok bool, inAuction bool)
	auctionTooltip(ai int, pal chartPalette) []tipLine
}

// chartPointerSink 指针移动时回传位置(用于 K 线 Overlay 定位)。
type chartPointerSink func(x, y float32, hover int, ok bool, tip []tipLine)

// chartHost 是承载图表的元素:内容信号变化时重绘,悬停只重绘光标与提示框。
// onHover 在悬停序号变化时回调(K 线信息栏使用),离开时 ok 为 false。
// nav 非 nil 时支持拖动平移、横向滚动平移、⌘ + 滚轮 / 双指捏合缩放、双击复位。
func (m *Model) chartHost(content *ui.Signal[chartContent], height float32, onHover func(idx int, ok bool), nav *chartNav, sink chartPointerSink) ui.Element {
	var box ui.Element
	hover := -1
	auction := -1
	dragging := false
	var startX float32
	var ptrX, ptrY float32
	set := func(i int) {
		if i == hover {
			return
		}
		hover = i
		if onHover != nil {
			onHover(i, i >= 0)
		}
		box.Repaint()
	}
	palFor := func() chartPalette {
		return chartPalette{
			up: m.UpColor.Peek(), down: m.DownColor.Peek(), text: colT2,
			warn: colWarn, blue: colAccent, purple: colPurple,
		}
	}
	emitSink := func() {
		if sink == nil {
			return
		}
		c := content.Peek()
		if c == nil || (hover < 0 && auction < 0) {
			sink(ptrX, ptrY, hover, false, nil)
			return
		}
		pal := palFor()
		var tips []tipLine
		if auction >= 0 {
			if ha, ok := c.(chartHoverAt); ok {
				tips = ha.auctionTooltip(auction, pal)
			}
		} else if kc, ok := c.(*klineChart); ok {
			tips = kc.klineTip(hover, pal)
		} else if k5, ok := c.(*klineFiveDayChart); ok {
			tips = k5.inner.klineTip(hover, pal)
		} else {
			tips = c.tooltip(hover, pal)
		}
		sink(ptrX, ptrY, hover, hover >= 0 || auction >= 0, tips)
	}
	plotW := func() float32 {
		c := content.Peek()
		if c == nil {
			return 1
		}
		b := box.Bounds()
		return geometryFor(ui.Rect{X: 0, Y: 0, W: b.W, H: b.H}, c).price.W
	}
	// anchorOf 把元素内的横坐标换算成绘图区内 0...1 的占比(缩放时保持该处的 K 线不动)。
	anchorOf := func(x float32) float32 {
		c := content.Peek()
		if c == nil {
			return .5
		}
		b := box.Bounds()
		g := geometryFor(ui.Rect{W: b.W, H: b.H}, c)
		return float32(math.Min(math.Max(float64((x-g.price.X)/g.price.W), 0), 1))
	}
	el := ui.Box().Ref(&box).Style(s.Width(s.Fill), s.Height(height), s.Position(s.Relative),
		s.Cursor(func() s.CursorShape {
			if nav == nil || !nav.enabled() {
				return s.CursorDefault
			}
			return s.CursorGrab
		})).
		Draw(func(p *ui.Painter, r ui.Rect) {
			c := content.Peek()
			if c == nil {
				return
			}
			pal := m.newPalette(p)
			g := geometryFor(r, c)
			c.draw(p, g, pal)
			if hover >= 0 {
				drawHover(p, r, g, c, hover, pal)
			} else if auction >= 0 {
				if ha, ok := c.(chartHoverAt); ok {
					drawTipAt(p, r, ha.auctionTooltip(auction, pal), ptrX, ptrY)
				}
			}
		}).
		OnPointerMove(func(x, y float32) {
			ptrX, ptrY = x, y
			c := content.Peek()
			if c == nil || dragging {
				auction = -1
				set(-1)
				emitSink()
				return
			}
			b := box.Bounds()
			g := geometryFor(ui.Rect{X: 0, Y: 0, W: b.W, H: b.H}, c)
			if ha, ok := c.(chartHoverAt); ok {
				idx, hit, inAuc := ha.hoverAt(x, y, g)
				if !hit {
					auction = -1
					set(-1)
					emitSink()
					return
				}
				if inAuc {
					auction, hover = idx, -1
					if onHover != nil {
						onHover(-1, false)
					}
					box.Repaint()
					emitSink()
					return
				}
				auction = -1
				set(idx)
				emitSink()
				return
			}
			frac := (x - g.price.X) / g.price.W
			if frac < -0.02 || frac > 1.02 {
				auction = -1
				set(-1)
				emitSink()
				return
			}
			if idx, ok := c.hoverIndex(float32(math.Min(math.Max(float64(frac), 0), 1))); ok {
				auction = -1
				set(idx)
			} else {
				set(-1)
			}
			emitSink()
		}).
		OnHover(func(in bool) {
			if !in {
				auction = -1
				set(-1)
				emitSink()
			}
		})
	if nav != nil {
		el = el.OnPointer(func(e ui.PointerEvent) {
			if !nav.enabled() {
				dragging = false
				return
			}
			switch e.Kind {
			case ui.PointerPress:
				if e.Button != 0 {
					return
				}
				if e.Clicks >= 2 {
					nav.reset()
					return
				}
				c := content.Peek()
				onMap := false
				if c != nil {
					b := box.Bounds()
					g := geometryFor(ui.Rect{X: 0, Y: 0, W: b.W, H: b.H}, c)
					onMap = g.mini.H > 0 && e.Y >= g.mini.Y-5
				}
				dragging, startX = true, e.X
				set(-1)
				nav.begin(onMap)
			case ui.PointerMove:
				if dragging && e.Button == 0 {
					nav.drag(e.X-startX, plotW())
				}
			case ui.PointerRelease, ui.PointerCancel:
				dragging = false
			}
		}).OnScroll(func(e ui.ScrollEvent) bool {
			if !nav.enabled() {
				return false
			}
			switch {
			case e.Mods&(ui.Super|ui.Ctrl) != 0:
				a := anchorOf(e.X)
				nav.zoom(math.Exp(float64(e.DY)*0.0025), a)
				return true
			case math.Abs(float64(e.DX)) > math.Abs(float64(e.DY)) || e.Mods&ui.Shift != 0:
				d := e.DX
				if d == 0 {
					d = e.DY
				}
				nav.scroll(d, plotW())
				return true
			}
			return false // 纵向滚动照常交给外层页面
		}).OnPinch(func(pc ui.Pinch) {
			if !nav.enabled() || pc.Scale <= 0 {
				return
			}
			a := anchorOf(pc.X)
			nav.zoom(1/float64(pc.Scale), a)
		})
	}
	ui.Effect(func() {
		content.Get()
		hover = -1
		box.Repaint()
	})
	return el
}

// drawTipAt 在指针旁绘制简易提示框(竞价区等)。
func drawTipAt(p *ui.Painter, r ui.Rect, lines []tipLine, ptrX, ptrY float32) {
	if len(lines) == 0 {
		return
	}
	var maxW, totalH float32
	layouts := make([]struct{ w, h float32 }, len(lines))
	for i, ln := range lines {
		l := p.ShapeText(ln.Text, chartNumStyle(10.5), 0)
		layouts[i].w, layouts[i].h = l.Width, l.Height
		maxW = float32(math.Max(float64(maxW), float64(l.Width)))
		totalH += l.Height
	}
	w, h := float32(math.Ceil(float64(maxW)))+14, float32(math.Ceil(float64(totalH)))+8
	left, top := placeTipBox(ptrX, ptrY, w, h, r.W, r.H)
	box := ui.Rect{X: left, Y: top, W: w, H: h}
	p.Fill(box, colWin.Alpha(.94), 6)
	p.Border(box, colT2.Alpha(.25), .5, 6)
	y := box.Y + 4
	for i, ln := range lines {
		drawText(p, ln.Text, box.X+7, y, alignLeft, ln.Color, 10.5, false)
		y += layouts[i].h
	}
}

// drawHover 十字光标竖线、光标点与提示框。
func drawHover(p *ui.Painter, r ui.Rect, g chartGeometry, c chartContent, idx int, pal chartPalette) {
	fx, fy, hasY := c.cursor(idx)
	x := float32(math.Round(float64(g.price.X+g.price.W*fx))) + .5
	bottom := g.price.Y + g.price.H
	if g.hasVol {
		bottom = g.volume.Y + g.volume.H
	}
	drawLine(p, x, g.price.Y, x, bottom, .8, pal.text.Alpha(.5))
	if hasY {
		p.FillPath((&ui.Path{}).Circle(x, g.price.Y+g.price.H*fy, 3), pal.theme.Resolve(colT1))
	}
	lines := c.tooltip(idx, pal)
	if len(lines) == 0 {
		return
	}
	var maxW, totalH float32
	layouts := make([]struct {
		w, h float32
	}, len(lines))
	for i, ln := range lines {
		l := p.ShapeText(ln.Text, chartNumStyle(10.5), 0)
		layouts[i].w, layouts[i].h = l.Width, l.Height
		maxW = float32(math.Max(float64(maxW), float64(l.Width)))
		totalH += l.Height
	}
	w, h := float32(math.Ceil(float64(maxW)))+14, float32(math.Ceil(float64(totalH)))+8
	left := float32(math.Min(math.Max(float64(x-w/2), float64(r.X)), float64(r.X+r.W-w)))
	box := ui.Rect{X: left, Y: g.price.Y + 4, W: w, H: h}
	p.Fill(box, colWin.Alpha(.94), 6)
	p.Border(box, pal.text.Alpha(.25), .5, 6)
	y := box.Y + 4
	for i, ln := range lines {
		drawText(p, ln.Text, box.X+7, y, alignLeft, ln.Color, 10.5, false)
		y += layouts[i].h
	}
}
