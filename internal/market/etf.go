package market

import (
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// IsETFForRank 榜单过滤:沪 5xxxxx、深 15/16xxxx 及 KindETF。
func IsETFForRank(sym data.Symbol) bool {
	if sym.Kind() == data.KindETF {
		return true
	}
	code := sym.Code
	switch sym.Market {
	case data.MarketSH:
		return strings.HasPrefix(code, "5")
	case data.MarketSZ:
		return strings.HasPrefix(code, "15") || strings.HasPrefix(code, "16")
	}
	return false
}

// SupportsStockFlow 是否可查询个股/ETF 资金流(指数等不支持)。
func SupportsStockFlow(sym data.Symbol) bool {
	if sym.IsFuture() {
		return false
	}
	switch sym.Kind() {
	case data.KindIndex:
		return false
	case data.KindFuture:
		return false
	}
	return sym.Market == data.MarketSH || sym.Market == data.MarketSZ || sym.Market == data.MarketBJ
}
