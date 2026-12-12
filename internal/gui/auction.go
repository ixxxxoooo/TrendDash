package gui

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/data"
	"github.com/ixxxxoooo/TrendDash/internal/intraday"
)

// minuteAuctionChart 在分时图左侧绘制集合竞价区。
type minuteAuctionChart struct {
	base    *minuteChart
	auc     *intraday.Auction
	curve   []intraday.Point
	aucFrac float32 // 竞价区占绘图区宽度比
}

func wrapMinuteAuction(base *minuteChart, auc *intraday.Auction, curve []intraday.Point) chartContent {
	if auc == nil && len(curve) == 0 {
		return base
	}
	return &minuteAuctionChart{base: base, auc: auc, curve: curve, aucFrac: 0.085}
}

func (c *minuteAuctionChart) hasVolume() bool            { return c.base.hasVolume() }
func (c *minuteAuctionChart) insets() (float32, float32) { return c.base.insets() }
func (c *minuteAuctionChart) aucWidth(g chartGeometry) float32 {
	return g.price.W * c.aucFrac / (1 - c.aucFrac)
}

func (c *minuteAuctionChart) same(o chartContent) bool {
	x, ok := o.(*minuteAuctionChart)
	if !ok {
		return c.base.same(o)
	}
	return c.base.same(x.base)
}

func (c *minuteAuctionChart) splitX(g chartGeometry) (aucW, mainX, mainW float32) {
	aucW = c.aucWidth(g)
	mainW = g.price.W - aucW
	mainX = g.price.X + aucW
	return aucW, mainX, mainW
}

func (c *minuteAuctionChart) draw(p *ui.Painter, g chartGeometry, pal chartPalette) {
	aucW, mainX, mainW := c.splitX(g)
	if aucW > 2 {
		ar := ui.Rect{X: g.price.X, Y: g.price.Y, W: aucW, H: g.price.H + g.volume.H}
		p.Fill(ar, pal.grid.Alpha(.35), 0)
		drawText(p, "竞价", g.price.X+aucW/2, g.price.Y+g.price.H+6, alignCenter, pal.text, 9, false)
		c.drawAuction(p, ui.Rect{X: g.price.X, Y: g.price.Y, W: aucW, H: g.price.H}, g.volume, pal)
		drawLine(p, mainX, g.price.Y, mainX, g.price.Y+g.price.H+g.volume.H, .8, pal.grid)
	}
	// 平移主图绘制区
	g2 := g
	g2.price = ui.Rect{X: mainX, Y: g.price.Y, W: mainW, H: g.price.H}
	g2.volume = ui.Rect{X: mainX, Y: g.volume.Y, W: mainW, H: g.volume.H}
	c.base.draw(p, g2, pal)
}

func (c *minuteAuctionChart) drawAuction(p *ui.Painter, pr, volR ui.Rect, pal chartPalette) {
	prev := c.base.series.PrevClose
	pts := c.curve
	if len(pts) == 0 && c.auc != nil {
		pts = []intraday.Point{{T: time.Now(), Price: c.auc.Open, Volume: c.auc.Volume}}
	}
	if len(pts) == 0 {
		return
	}
	prices := make([]float64, len(pts))
	vols := make([]float64, len(pts))
	for i, pt := range pts {
		prices[i], vols[i] = pt.Price, pt.Volume
	}
	dev := prev * 0.003
	for _, v := range prices {
		dev = math.Max(dev, math.Abs(v-prev))
	}
	lo, hi := prev-dev*1.1, prev+dev*1.1
	span := math.Max(hi-lo, 1e-9)
	yOf := func(v float64) float32 { return pr.Y + pr.H*(1-float32((v-lo)/span)) }
	n := len(pts)
	xOf := func(i int) float32 {
		if n <= 1 {
			return pr.X + 2
		}
		return pr.X + 2 + (pr.W-4)*float32(i)/float32(n-1)
	}
	dec := c.base.series.Decimals()
	line := make([][2]float32, n)
	for i, pt := range pts {
		line[i] = [2]float32{xOf(i), yOf(pt.Price)}
	}
	path := &ui.Path{}
	path.MoveTo(line[0][0], line[0][1])
	for i := 1; i < len(line); i++ {
		path.LineTo(line[i][0], line[i][1])
	}
	p.StrokePath(path.Cap(ui.ButtCap).Dash(0, 3, 2), 1.2, pal.blue)
	if c.auc != nil {
		ex := pr.X + pr.W - 2
		p.FillPath((&ui.Path{}).Circle(ex, yOf(c.auc.Open), 3), pal.blue)
	}
	maxV := 1.0
	for _, v := range vols {
		maxV = math.Max(maxV, v)
	}
	for i, v := range vols {
		bh := float32(v/maxV) * volR.H * 0.35
		p.Fill(ui.Rect{X: xOf(i) - 1.5, Y: volR.Y + volR.H - bh, W: 3, H: bh}, pal.blue.Alpha(.5), 0)
	}
	if c.auc != nil {
		_ = dec
	}
}

func (c *minuteAuctionChart) hoverAuction(x float32, g chartGeometry) (int, bool) {
	aucW, _, _ := c.splitX(g)
	if x < g.price.X || x >= g.price.X+aucW {
		return -1, false
	}
	if len(c.curve) == 0 {
		return 0, true
	}
	rel := (x - g.price.X - 2) / (aucW - 4)
	idx := int(math.Round(float64(rel * float32(len(c.curve)-1))))
	return min(max(idx, 0), len(c.curve)-1), true
}

func (c *minuteAuctionChart) hoverIndex(f float32) (int, bool) {
	return c.base.hoverIndex(f)
}

func (c *minuteAuctionChart) hoverAt(x, y float32, g chartGeometry) (int, bool, bool) {
	if ai, ok := c.hoverAuction(x, g); ok {
		return ai, true, true
	}
	_, mainX, mainW := c.splitX(g)
	frac := (x - mainX) / mainW
	if frac < 0 || frac > 1 {
		return -1, false, false
	}
	idx, ok := c.base.hoverIndex(frac)
	return idx, ok, false
}

func (c *minuteAuctionChart) cursor(idx int) (float32, float32, bool) {
	return c.base.cursor(idx)
}

func (c *minuteAuctionChart) tooltip(idx int, pal chartPalette) []tipLine {
	return c.base.tooltip(idx, pal)
}

func (c *minuteAuctionChart) auctionTooltip(ai int, pal chartPalette) []tipLine {
	prev := c.base.series.PrevClose
	dec := c.base.series.Decimals()
	pts := c.curve
	if ai < 0 || ai >= len(pts) {
		if c.auc != nil {
			return []tipLine{
				{"09:25 · 集合竞价(开盘价)", pal.text},
				{fmtPrice(c.auc.Open, dec) + "  " + fmtPercent(c.auc.GapPct), pal.trend(trendOfDiff(c.auc.GapPct, 1e-9))},
				{"竞价量 " + fmtVolume(c.auc.Volume), pal.text},
				{"竞价额 " + fmtAmount(c.auc.Amount), pal.text},
			}
		}
		return nil
	}
	pt := pts[ai]
	tm := chinatime.In(pt.T).Format("15:04")
	col := pal.trend(trendOfDiff(pt.Price-prev, 1e-9))
	pct := 0.0
	if prev > 0 {
		pct = (pt.Price - prev) / prev * 100
	}
	title := tm + " · 集合竞价"
	if ai == len(pts)-1 {
		title += "(开盘价)"
	}
	lines := []tipLine{
		{title, pal.text},
		{fmtPrice(pt.Price, dec) + "  " + fmtPercent(pct), col},
		{"累计匹配量 " + fmtVolume(pt.Volume), pal.text},
	}
	if ai == len(pts)-1 && c.auc != nil {
		lines = append(lines, tipLine{"竞价额 " + fmtAmount(c.auc.Amount) + " · 量比 " + fmtPlainPercent(c.auc.Ratio), pal.text})
	} else {
		lines = append(lines, tipLine{"09:20 后不可撤单;过程曲线由本机盘前记录", pal.text})
	}
	return lines
}

func hasAuction(sym data.Symbol) bool {
	if sym.IsFuture() {
		return false
	}
	switch sym.Kind() {
	case data.KindMain, data.KindGem, data.KindStar, data.KindBeijing, data.KindETF:
		return true
	default:
		return false
	}
}
