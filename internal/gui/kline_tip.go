package gui

import (
	"fmt"
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// klineTipPayload K 线悬浮窗所需上下文。
type klineTipPayload struct {
	Sym      data.Symbol
	Period   data.KLinePeriod
	All      []data.KLineBar
	MA       [4][]float64 // 5/10/20/60,全长
	VisStart int
	VisIdx   int
	Decimals int
}

// klineTipLines 生成悬浮窗正文行(供测试断言与 Overlay 展示)。
func klineTipLines(p klineTipPayload, pal chartPalette) []tipLine {
	if p.VisIdx < 0 || len(p.All) == 0 {
		return nil
	}
	gi := p.VisStart + p.VisIdx
	if gi < 0 || gi >= len(p.All) {
		return nil
	}
	b := p.All[gi]
	prev := b.Open
	if gi > 0 {
		prev = p.All[gi-1].Close
	}
	d := p.Decimals
	if d <= 0 {
		d = p.Sym.Kind().Decimals()
	}
	chg := b.Close - prev
	pc := 0.0
	if prev > 0 {
		pc = chg / prev * 100
	}
	col := pal.trend(trendOfDiff(chg, 1e-9))
	last := p.All[len(p.All)-1]
	toNow := 0.0
	gap := len(p.All) - 1 - gi
	if gap > 0 && b.Close > 0 {
		toNow = (last.Close/b.Close - 1) * 100
	}
	amp := 0.0
	if prev > 0 {
		amp = (b.High - b.Low) / prev * 100
	}
	volLots := b.Volume
	amt := b.Amount
	if amt <= 0 && volLots > 0 {
		avg := (b.Open + b.High + b.Low + b.Close) / 4
		amt = volLots * 100 * avg
	}
	title := klineTipTitle(b.Date, p.Period, p.Sym)
	var lines []tipLine
	lines = append(lines, tipLine{title, pal.text})
	lines = append(lines,
		tipLine{fmt.Sprintf("开 %s  高 %s  低 %s  收 %s", fmtPrice(b.Open, d), fmtPrice(b.High, d), fmtPrice(b.Low, d), fmtPrice(b.Close, d)), col},
		tipLine{fmt.Sprintf("量 %s  额 %s  振幅 %s", fmtVolume(volLots), fmtAmount(amt), fmtPlainPercent(amp)), pal.text},
		tipLine{fmt.Sprintf("当期涨跌 %s  %s", fmtSigned(chg, d), fmtPercent(pc)), col},
	)
	if gap > 0 {
		lines = append(lines, tipLine{fmt.Sprintf("至今涨跌 %s", fmtPercent(toNow)), pal.trend(trendOfDiff(toNow, 1e-9))})
	} else {
		lines = append(lines, tipLine{"至今涨跌 —(最新一根)", pal.text})
	}
	maTxt := klineTipMA(gi, p.MA, d)
	if maTxt != "" {
		lines = append(lines, tipLine{maTxt, pal.text})
	}
	return lines
}

func klineTipTitle(date string, period data.KLinePeriod, sym data.Symbol) string {
	kn := period.Title()
	switch period {
	case data.PeriodWeek:
		kn = "周K"
	case data.PeriodMonth:
		kn = "月K"
	case data.PeriodDay:
		kn = "日K"
	default:
		if period.IsMinute() {
			kn = strings.TrimPrefix(period.Title(), "")
		}
	}
	extra := date
	if t, err := time.Parse("2006-01-02", strings.TrimSpace(date[:min(len(date), 10)])); err == nil && !period.IsMinute() {
		if period == data.PeriodWeek {
			// 周 K 显示区间:当周首尾
			extra = date + " " + weekdayCN(t)
		} else if period == data.PeriodMonth {
			extra = date[:7] + " 月"
		} else {
			extra = date + " " + weekdayCN(t)
		}
	}
	_ = sym
	return extra + " · " + kn
}

func weekdayCN(t time.Time) string {
	wk := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	return wk[int(chinatime.In(t).Weekday())]
}

func klineTipMA(gi int, ma [4][]float64, d int) string {
	names := []string{"MA5", "MA10", "MA20", "MA60"}
	cols := []string{} // 纯文本,颜色在 Overlay 分行着色
	parts := make([]string, 0, 4)
	for k, arr := range ma {
		if gi >= len(arr) || math.IsNaN(arr[gi]) {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %s", names[k], fmtPrice(arr[gi], d)))
	}
	if len(parts) == 0 {
		return ""
	}
	_ = cols
	return strings.Join(parts, "  ")
}

// placeTipBox 悬浮窗定位:默认在指针右下,靠右/下边缘时翻转。
func placeTipBox(ptrX, ptrY, boxW, boxH, hostW, hostH float32) (x, y float32) {
	x, y = ptrX+18, ptrY+16
	if x+boxW > hostW-4 {
		x = ptrX - boxW - 18
	}
	if y+boxH > hostH-4 {
		y = hostH - boxH - 4
	}
	if x < 4 {
		x = 4
	}
	if y < 4 {
		y = 4
	}
	return x, y
}

// tipLinesVM 悬浮窗文本(切片不可比较,包一层)。
type tipLinesVM struct{ Lines []tipLine }

// klineTipOverlay 在图表区上方绘制跟随鼠标的 K 线悬浮窗。
func klineTipOverlay(tip *ui.Signal[tipLinesVM], at *ui.Signal[[2]float32], show func() bool) {
	ui.Show(show, func() {
		ui.Overlay(func() {
			ui.Dynamic(func() {
				lines := tip.Get().Lines
				if len(lines) == 0 {
					return
				}
				px, py := at.Get()[0], at.Get()[1]
				ui.Column().Style(
					s.Position(s.Absolute), s.Left(px), s.Top(py),
					s.PaddingX(10), s.PaddingY(6), s.Gap(2), s.Radius(8),
					s.Background(colWin.Alpha(.94)), s.BorderWidth(.5), s.BorderColor(colSep),
					tnum, s.FontSize(10.5), s.MaxWidth(360),
				).Children(func() {
					for _, ln := range lines {
						ui.Text(ln.Text).Style(s.TextColor(ln.Color), s.NoWrap(false))
					}
				})
			})
		})
	})
}
