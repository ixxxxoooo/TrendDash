package market

import (
	"math"
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

const limitPriceTol = 0.01

// limitRatio 涨跌停幅度(小数)。
func limitRatio(sym data.Symbol, name string) float64 {
	up := strings.ToUpper(name)
	if strings.Contains(up, "ST") {
		return 0.05
	}
	switch sym.Kind() {
	case data.KindGem, data.KindStar:
		return 0.20
	case data.KindBeijing:
		return 0.30
	default:
		return 0.10
	}
}

func roundPrice2(p float64) float64 {
	return math.Round(p*100) / 100
}

func limitPrices(prev float64, ratio float64) (up, down float64) {
	if prev <= 0 {
		return 0, 0
	}
	up = roundPrice2(prev * (1 + ratio))
	down = roundPrice2(prev * (1 - ratio))
	return up, down
}

func nearPrice(a, b float64) bool {
	if a <= 0 || b <= 0 {
		return false
	}
	return math.Abs(a-b) <= limitPriceTol
}

func isLimitUp(sym data.Symbol, name string, prev, trade, pct float64) bool {
	r := limitRatio(sym, name)
	up, _ := limitPrices(prev, r)
	if !nearPrice(trade, up) {
		return false
	}
	return pct >= r*100-0.15
}

func isLimitDown(sym data.Symbol, name string, prev, trade, pct float64) bool {
	r := limitRatio(sym, name)
	_, down := limitPrices(prev, r)
	if !nearPrice(trade, down) {
		return false
	}
	return pct <= -r*100+0.15
}

func classifyBoard(sym data.Symbol) BoardKind {
	switch sym.Market {
	case data.MarketBJ:
		return BoardBJ
	case data.MarketSH:
		switch sym.Kind() {
		case data.KindStar:
			return BoardSTAR
		default:
			return BoardSHMain
		}
	case data.MarketSZ:
		switch sym.Kind() {
		case data.KindGem:
			return BoardChiNext
		default:
			return BoardSZMain
		}
	}
	return BoardSHMain
}

func isSuspended(trade float64, vol int64, pct float64) bool {
	if trade <= 0 {
		return true
	}
	if vol == 0 && pct == 0 {
		return true
	}
	return false
}
