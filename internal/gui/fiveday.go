package gui

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/core"
	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/intraday"
)

// fiveDayMinuteChart 连续 5 个交易日的分时拼接。
type fiveDayMinuteChart struct {
	fd             intraday.FiveDay
	basePrev       float64
	redUp, stealth bool
	aucOn          bool
	barsPerDay     int
	totalPts       int
}

func newFiveDayMinuteChart(fd intraday.FiveDay, aucOn, redUp, stealth bool) *fiveDayMinuteChart {
	if len(fd.Days) == 0 {
		return &fiveDayMinuteChart{fd: fd, redUp: redUp, stealth: stealth, aucOn: aucOn}
	}
	pd := 240
	if len(fd.Days[0].Bars) > 0 {
		pd = fd.Days[0].Bars[len(fd.Days[0].Bars)-1].Index + 1
		if pd <= 0 {
			pd = 240
		}
	}
	return &fiveDayMinuteChart{
		fd: fd, basePrev: fd.Days[0].PrevClose, aucOn: aucOn, redUp: redUp, stealth: stealth,
		barsPerDay: pd, totalPts: pd * len(fd.Days),
	}
}

func dayOpenPrice(d intraday.DayMinutes) float64 {
	if len(d.Bars) > 0 {
		return d.Bars[0].Price
	}
	if d.Auction != nil {
		return d.Auction.Open
	}
	return 0
}

func (c *fiveDayMinuteChart) hasVolume() bool { return c.totalPts > 0 }

func (c *fiveDayMinuteChart) insets() (float32, float32) { return 62, 54 }

func (c *fiveDayMinuteChart) same(o chartContent) bool {
	x, ok := o.(*fiveDayMinuteChart)
	if !ok || x.aucOn != c.aucOn || x.redUp != c.redUp || x.stealth != c.stealth || len(x.fd.Days) != len(c.fd.Days) {
		return false
	}
	if len(c.fd.Days) == 0 {
		return true
	}
	a, b := c.fd.Days[len(c.fd.Days)-1], x.fd.Days[len(x.fd.Days)-1]
	return len(a.Bars) == len(b.Bars) && (len(a.Bars) == 0 || a.Bars[len(a.Bars)-1] == b.Bars[len(b.Bars)-1])
}

func (c *fiveDayMinuteChart) flatPrices() []float64 {
	var out []float64
	for _, d := range c.fd.Days {
		for _, b := range d.Bars {
			out = append(out, b.Price)
		}
	}
	return out
}

func (c *fiveDayMinuteChart) flatVols() []float64 {
	var out []float64
	for _, d := range c.fd.Days {
		for _, b := range d.Bars {
			out = append(out, b.Volume)
		}
	}
	return out
}

func (c *fiveDayMinuteChart) hoverIndex(f float32) (int, bool) {
	if c.totalPts <= 1 {
		return 0, false
	}
	h := int(math.Round(float64(f * float32(c.totalPts-1))))
	if h < 0 || h >= c.totalPts {
		return 0, false
	}
	return h, true
}

func (c *fiveDayMinuteChart) cursor(idx int) (float32, float32, bool) {
	if c.totalPts <= 1 {
		return 0, 0, false
	}
	x := float32(idx) / float32(c.totalPts-1)
	prices := c.flatPrices()
	if idx < 0 || idx >= len(prices) {
		return x, 0, false
	}
	lo, hi := minuteRange(c.basePrev, prices)
	return x, 1 - float32((prices[idx]-lo)/math.Max(hi-lo, 1e-9)), true
}

func (c *fiveDayMinuteChart) locate(idx int) (day int, bar int, ok bool) {
	if idx < 0 || c.barsPerDay <= 0 {
		return 0, 0, false
	}
	day = idx / c.barsPerDay
	bar = idx % c.barsPerDay
	if day >= len(c.fd.Days) {
		return 0, 0, false
	}
	return day, bar, true
}

func (c *fiveDayMinuteChart) tooltip(idx int, pal chartPalette) []tipLine {
	di, bi, ok := c.locate(idx)
	if !ok {
		return nil
	}
	d := c.fd.Days[di]
	price, vol := 0.0, 0.0
	if bi < len(d.Bars) {
		price, vol = d.Bars[bi].Price, d.Bars[bi].Volume
	} else if len(d.Bars) > 0 {
		price = d.Bars[len(d.Bars)-1].Price
	}
	dec := c.fd.Symbol.Kind().Decimals()
	prev := d.PrevClose
	col := pal.trend(trendOfDiff(price-prev, 1e-9))
	lines := []tipLine{
		{formatYMD(d.Date) + " " + fiveDayBarTime(bi, c.barsPerDay) + " · 5日", pal.text},
		{fmtPrice(price, dec) + "  " + fmtPercent((price-prev)/math.Max(prev, 1e-9)*100), col},
		{"较5日前 " + fmtPercent((price-c.basePrev)/math.Max(c.basePrev, 1e-9)*100), pal.trend(trendOfDiff(price-c.basePrev, 1e-9))},
		{"量 " + fmtVolume(vol), pal.text},
	}
	if c.aucOn && bi == 0 && d.Auction != nil {
		lines = append(lines, tipLine{fmt.Sprintf("竞价:开盘 %s(%s) · %s", fmtPrice(d.Auction.Open, dec), fmtPercent(d.Auction.GapPct), fmtVolume(d.Auction.Volume)), pal.text})
	}
	return lines
}

func formatYMD(ymd string) string {
	if len(ymd) == 8 {
		return ymd[:4] + "-" + ymd[4:6] + "-" + ymd[6:8]
	}
	return ymd
}

func fiveDayBarTime(barIdx, total int) string {
	if total <= 0 {
		return "09:30"
	}
	mins := 9*60 + 30 + int(math.Round(float64(barIdx+1)/float64(total)*240))
	if barIdx+1 > total/2 {
		mins += 90
	}
	return fmt.Sprintf("%02d:%02d", mins/60, mins%60)
}

func (c *fiveDayMinuteChart) draw(p *ui.Painter, g chartGeometry, pal chartPalette) {
	c.drawPrice(p, g.price, pal)
	if g.hasVol {
		c.drawVolume(p, g.volume, pal)
	}
}

func (c *fiveDayMinuteChart) drawPrice(p *ui.Painter, r ui.Rect, pal chartPalette) {
	prices := c.flatPrices()
	if len(prices) == 0 {
		return
	}
	lo, hi := minuteRange(c.basePrev, prices)
	span := math.Max(hi-lo, 1e-9)
	dec := c.fd.Symbol.Kind().Decimals()
	xOf := func(i int) float32 {
		if c.totalPts <= 1 {
			return r.X
		}
		return r.X + r.W*float32(i)/float32(c.totalPts-1)
	}
	yOf := func(v float64) float32 { return r.Y + r.H*(1-float32((v-lo)/span)) }
	paneBackground(p, r, pal)
	for k := -2; k <= 2; k++ {
		v := hi - (hi-lo)*float64(k+2)/4
		yy := yOf(v)
		drawLine(p, r.X, yy, r.X+r.W, yy, .5, pal.grid)
		drawText(p, fmtPrice(v, dec), r.X-6, yy, alignRight, pal.trend(trendOfDiff(v-c.basePrev, 1e-9)), 10, true)
	}
	for di := 1; di < len(c.fd.Days); di++ {
		x := xOf(di * c.barsPerDay)
		drawLine(p, x, r.Y, x, r.Y+r.H, .8, pal.grid)
	}
	dashedH(p, r.X, r.X+r.W, yOf(c.basePrev), 1, 4, 3, pal.text.Alpha(.7))
	pts := make([][2]float32, len(prices))
	for i, v := range prices {
		pts[i] = [2]float32{xOf(i), yOf(v)}
	}
	line := pal.trend(trendOfDiff(prices[len(prices)-1]-c.basePrev, 1e-9))
	area := &ui.Path{}
	area.MoveTo(pts[0][0], r.Y+r.H)
	for _, pt := range pts {
		area.LineTo(pt[0], pt[1])
	}
	area.LineTo(pts[len(pts)-1][0], r.Y+r.H).Close()
	p.FillPathGradient(area, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: line.Alpha(.25), At: 0}, {Color: line.Alpha(.02), At: 1},
	}})
	p.StrokePolyline(pts, 1.3, line)
	for di, d := range c.fd.Days {
		lbl := d.Date
		if len(lbl) >= 8 {
			lbl = lbl[4:6] + "-" + lbl[6:8]
		}
		drawText(p, lbl, xOf(di*c.barsPerDay+c.barsPerDay/2), r.Y+r.H+3, alignCenter, pal.text, 10, false)
		if c.aucOn && d.Auction != nil {
			x := xOf(di * c.barsPerDay)
			y := yOf(dayOpenPrice(d))
			p.FillPath((&ui.Path{}).Circle(x, y, 3), pal.theme.Resolve(colWin))
			p.StrokePolyline([][2]float32{{x, y}, {x + 1, y}}, 1.4, pal.blue)
		}
	}
}

func (c *fiveDayMinuteChart) drawVolume(p *ui.Painter, r ui.Rect, pal chartPalette) {
	vols := c.flatVols()
	prices := c.flatPrices()
	maxV := 1.0
	for _, v := range vols {
		maxV = math.Max(maxV, v)
	}
	scale := r.H / float32(maxV*1.1)
	width := float32(math.Max(1.5, float64(r.W/float32(max(c.totalPts, 1)))*0.8))
	xOf := func(i int) float32 {
		if c.totalPts <= 1 {
			return r.X
		}
		return r.X + r.W*float32(i)/float32(c.totalPts-1)
	}
	for i, v := range vols {
		up := true
		if i > 0 {
			up = prices[i] >= prices[i-1]
		}
		col := pal.down
		if up {
			col = pal.up
		}
		h := float32(v) * scale
		p.Fill(ui.Rect{X: xOf(i) - width/2, Y: r.Y + r.H - h, W: width, H: h}, col, 0)
	}
}

// klineFiveDayChart 最近 5 根日 K 的放大视图。
type klineFiveDayChart struct {
	inner *klineChart
}

func newKlineFiveDayChart(se data.KLineSeries, ind core.KIndicator, redUp, stealth bool) chartContent {
	n := len(se.Bars)
	start := max(0, n-5)
	sub := se
	sub.Bars = se.Bars[start:]
	view := klineView{Count: len(sub.Bars), Off: 0}
	if view.Count == 0 {
		view.Count = 5
	}
	kc := newKLineChart(sub, view, ind, redUp, stealth)
	return &klineFiveDayChart{inner: kc}
}

func (c *klineFiveDayChart) hasVolume() bool            { return c.inner.hasVolume() }
func (c *klineFiveDayChart) insets() (float32, float32) { return c.inner.insets() }
func (c *klineFiveDayChart) same(o chartContent) bool   { return c.inner.same(o) }
func (c *klineFiveDayChart) draw(p *ui.Painter, g chartGeometry, pal chartPalette) {
	c.inner.draw(p, g, pal)
}
func (c *klineFiveDayChart) hoverIndex(f float32) (int, bool) { return c.inner.hoverIndex(f) }
func (c *klineFiveDayChart) cursor(idx int) (float32, float32, bool) {
	return c.inner.cursor(idx)
}
func (c *klineFiveDayChart) tooltip(idx int, pal chartPalette) []tipLine {
	return c.inner.tooltip(idx, pal)
}
