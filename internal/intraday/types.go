package intraday

import "github.com/ixxxxoooo/TrendDash/internal/data"

// DayMinutes 单个交易日的分时与集合竞价结果。
type DayMinutes struct {
	Date      string // yyyyMMdd
	PrevClose float64
	Bars      []data.MinuteBar // Index 沿 A 股横轴 0..240;Volume 为每分钟成交量(手)
	Auction   *Auction
}

// Auction 开盘集合竞价撮合结果(09:25 确定),非 9:15–9:25 的过程曲线。
type Auction struct {
	Date   string
	Open   float64 // 竞价成交价=开盘价
	Volume float64 // 竞价成交量(手)
	Amount float64 // 竞价成交额(元)
	GapPct float64 // 相对昨收的高开低开百分比
	Ratio  float64 // 竞价额占上一交易日全天成交额(%),不可得时为 0
}

// FiveDay 最近至多 5 个交易日的分时(升序)。
type FiveDay struct {
	Symbol data.Symbol
	Days   []DayMinutes
	Source data.ProviderID
}
