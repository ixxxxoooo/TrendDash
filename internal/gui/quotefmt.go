package gui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 行情字段:界面里所有「价格/涨跌/开高低」文本与颜色都由此统一生成。
type field int

const (
	fPrice field = iota // 现价
	fChg                // 涨跌额
	fPct                // 涨跌幅
	fOpen               // 今开
	fHigh               // 最高
	fLow                // 最低
	fPrev               // 昨收/昨结
	fAmp                // 振幅
)

// text 返回字段的展示文本;无有效行情时为 "--"。
func (vm QuoteVM) text(f field) string {
	if !vm.OK {
		return "--"
	}
	q := vm.Q
	d := q.Decimals()
	switch f {
	case fPrice:
		return fmtPrice(q.Price, d)
	case fChg:
		return fmtSigned(q.Change(), d)
	case fPct:
		return fmtPercent(q.ChangePercent())
	case fOpen:
		if q.Open <= 0 {
			return "--"
		}
		return fmtPrice(q.Open, d)
	case fHigh:
		if q.High <= 0 {
			return "--"
		}
		return fmtPrice(q.High, d)
	case fLow:
		if q.Low <= 0 {
			return "--"
		}
		return fmtPrice(q.Low, d)
	case fPrev:
		return fmtPrice(q.PrevClose, d)
	case fAmp:
		if q.PrevClose <= 0 || q.High <= 0 || q.Low <= 0 {
			return "--"
		}
		return fmtPlainPercent((q.High - q.Low) / q.PrevClose * 100)
	}
	return ""
}

// trend 返回字段的涨跌方向:现价类按涨跌额判断,开高低按相对昨收判断。
func (vm QuoteVM) trend(f field) data.Trend {
	if !vm.OK {
		return data.TrendFlat
	}
	q := vm.Q
	var v float64
	switch f {
	case fOpen:
		v = q.Open - q.PrevClose
	case fHigh:
		v = q.High - q.PrevClose
	case fLow:
		v = q.Low - q.PrevClose
	case fPrev, fAmp:
		return data.TrendFlat
	default:
		return q.Trend()
	}
	eps := math.Pow(10, -float64(q.Decimals())) / 2
	switch {
	case v > eps:
		return data.TrendUp
	case v < -eps:
		return data.TrendDown
	}
	return data.TrendFlat
}

// trendColor 把涨跌方向映射为当前偏好下的颜色(红涨绿跌 / 摸鱼模式降饱和)。
// 在绑定里调用时会自动订阅偏好变化。
func (m *Model) trendColor(t data.Trend) s.Color {
	switch t {
	case data.TrendUp:
		return m.UpColor.Get()
	case data.TrendDown:
		return m.DownColor.Get()
	}
	return colT2
}

// quoteText 返回随行情更新的文本函数。
func (m *Model) quoteText(vm interface{ Get() QuoteVM }, f field) func() string {
	return func() string { return vm.Get().text(f) }
}

// quoteColor 返回随行情与偏好更新的颜色函数。
func (m *Model) quoteColor(vm interface{ Get() QuoteVM }, f field) func() s.Color {
	return func() s.Color { return m.trendColor(vm.Get().trend(f)) }
}
