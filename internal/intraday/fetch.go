package intraday

import (
	"context"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

const fiveDayURL = "https://web.ifzq.gtimg.cn/appstock/app/day/query?code="

// FetchFiveDay 拉取腾讯 5 日分时;仅 A 股个股/ETF/指数。
func FetchFiveDay(ctx context.Context, h data.HTTPClient, sym data.Symbol) (FiveDay, error) {
	if sym.IsFuture() {
		return FiveDay{}, data.ErrUnsupported
	}
	body, err := h.Get(ctx, fiveDayURL+sym.Full(), nil)
	if err != nil {
		return FiveDay{}, err
	}
	return ParseFiveDay(body, sym)
}
