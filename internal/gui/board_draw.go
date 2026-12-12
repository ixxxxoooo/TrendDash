package gui

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/market"
)

// ratioBar 涨 / 平 / 跌比例条。
func ratioBar(m *Model, up, flat, down int, h float32) ui.Element {
	var box ui.Element
	el := ui.Box().Ref(&box).Style(s.Width(s.Fill), s.Height(h)).Draw(func(p *ui.Painter, r ui.Rect) {
		drawRatioBar(p, r, up, flat, down, h, m.newPalette(p))
	})
	ui.Effect(func() {
		m.UpColor.Get()
		m.DownColor.Get()
		box.Repaint()
	})
	return el
}

func drawRatioBar(p *ui.Painter, r ui.Rect, up, flat, down int, h float32, pal chartPalette) {
	total := float64(up + flat + down)
	if total <= 0 {
		p.Fill(r, colChip, h/2)
		return
	}
	p.Fill(r, colChip, h/2)
	x := r.X
	w := func(n int) float32 {
		if n <= 0 {
			return 0
		}
		return r.W * float32(float64(n)/total)
	}
	if seg := w(up); seg > 0 {
		p.Fill(ui.Rect{X: x, Y: r.Y, W: seg, H: h}, pal.up, h/2)
		x += seg
	}
	if seg := w(flat); seg > 0 {
		p.Fill(ui.Rect{X: x, Y: r.Y, W: seg, H: h}, colT3, h/2)
		x += seg
	}
	if seg := w(down); seg > 0 {
		p.Fill(ui.Rect{X: x, Y: r.Y, W: seg, H: h}, pal.down, h/2)
	}
}

// histBar 涨跌分布柱图画布。
func histBar(m *Model, b market.Breadth) ui.Element {
	var box ui.Element
	el := ui.Box().Ref(&box).Style(s.Width(s.Fill), s.Height(118)).Draw(func(p *ui.Painter, r ui.Rect) {
		vals := b.Histogram
		mx := 1
		for _, n := range vals {
			if n > mx {
				mx = n
			}
		}
		n := len(market.HistBinLabels)
		if n == 0 {
			return
		}
		gap := float32(3)
		cell := (r.W - gap*float32(n-1)) / float32(n)
		pal := m.newPalette(p)
		for i := 0; i < n; i++ {
			v := vals[i]
			cx := r.X + float32(i)*(cell+gap)
			bh := float32(3)
			if mx > 0 && v > 0 {
				bh = float32(math.Max(3, float64(v)/float64(mx)*74))
			}
			var col s.Color
			switch {
			case i < 6:
				col = pal.down
			case i == 6:
				col = colT3
			default:
				col = pal.up
			}
			if i == 0 || i == 12 {
				col = col.Alpha(1)
			}
			barR := ui.Rect{X: cx + cell*0.15, Y: r.Y + (r.H - bh - 14), W: cell * 0.7, H: bh}
			p.Fill(barR, col, 2)
		}
	})
	up := m.UpColor
	down := m.DownColor
	ui.Effect(func() {
		up.Get()
		down.Get()
		box.Repaint()
	})
	return el
}

// dvBar 对称对比条(净额正负)。
func dvBar(m *Model, v, max float64, h float32) ui.Element {
	var box ui.Element
	return ui.Box().Ref(&box).Style(s.Height(h), s.Grow(1), s.Basis(0), s.MinWidth(40)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, colChip, h/2)
		mid := r.X + r.W/2
		p.Fill(ui.Rect{X: mid - 0.5, Y: r.Y, W: 1, H: h}, colSep, 0)
		if max <= 0 {
			return
		}
		w := float32(math.Min(1, math.Abs(v)/max)) * (r.W / 2)
		pal := m.newPalette(p)
		if v < 0 {
			p.Fill(ui.Rect{X: mid - w, Y: r.Y, W: w, H: h}, pal.down, h/2)
		} else if v > 0 {
			p.Fill(ui.Rect{X: mid, Y: r.Y, W: w, H: h}, pal.up, h/2)
		}
	})
}

// amt5Bars 近 5 日成交额 + 今日小柱。
func amt5Bars(m *Model, turn market.TurnoverInsight) {
	bars := turn.Bars5
	mx := turn.Today
	for _, b := range bars {
		if b.Value > mx {
			mx = b.Value
		}
	}
	if mx <= 0 {
		mx = 1
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(34), s.Gap(4), s.Align(s.End), s.MarginBottom(8)).Children(func() {
		for _, b := range bars {
			b := b
			h := float32(6)
			if mx > 0 {
				h = float32(math.Max(6, b.Value/mx*30))
			}
			bg := colChip
			if b.Today {
				bg = colAccent
			}
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Justify(s.End)).Children(func() {
				ui.Text(func() string {
					if b.Today {
						return fmt.Sprintf("%.2f", b.Value/10000)
					}
					return ""
				}).Style(s.FontSize(9), s.TextColor(colT3), tnum)
				ui.Box().Style(s.Width(s.Fill), s.Height(h), s.Radius(2), s.Background(bg))
			})
		}
	})
}

// rankBar 榜单横向条形。
func rankBar(m *Model, v, max float64, h float32) ui.Element {
	return ui.Box().Style(s.Height(h), s.Grow(1), s.Basis(0), s.MinWidth(24)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, colChip, h/2)
		if max <= 0 {
			return
		}
		w := float32(math.Abs(v)/max) * r.W
		if w < 2 {
			w = 2
		}
		pal := m.newPalette(p)
		col := pal.up
		if v < 0 {
			col = pal.down
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: h}, col, h/2)
	})
}
