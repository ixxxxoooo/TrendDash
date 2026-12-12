package history

import "github.com/ixxxxoooo/TrendDash/internal/data"

// Eligible 是否支持本包的一次性全历史同步(沪深京个股、ETF、指数)。
func Eligible(sym data.Symbol) bool {
	if sym.IsFuture() {
		return false
	}
	switch sym.Market {
	case data.MarketSH, data.MarketSZ, data.MarketBJ:
		return true
	default:
		return false
	}
}
