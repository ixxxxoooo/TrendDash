package market

import (
	"context"
	"encoding/json"
	"net/url"
	"sort"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func (c *sinaClient) fetchStockRank(ctx context.Context, dir FlowDirection, top int, now time.Time) (StockFlowRank, error) {
	if top <= 0 {
		top = 6
	}
	asc := "0"
	if dir == FlowOut {
		asc = "1"
	}
	q := url.Values{
		"sort": {"netamount"},
		"asc":  {asc},
		"num":  {"80"},
	}
	u := moneyURL("MoneyFlow.ssl_bkzj_ssggzj", q.Encode())
	raw, err := c.http.Get(ctx, u, nil)
	if err != nil {
		return StockFlowRank{}, err
	}
	var rows []mfStockRankRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return StockFlowRank{}, err
	}
	out := StockFlowRank{Direction: dir, UpdatedAt: now}
	for _, r := range rows {
		sym, ok := data.ParseSymbol(r.Symbol)
		if !ok || IsETFForRank(sym) {
			continue
		}
		mainY := yuanToYi(float64(r.R0Net) + float64(r.R1Net))
		if mainY == 0 {
			mainY = yuanToYi(float64(r.NetAmount))
		}
		out.Rows = append(out.Rows, StockFlowRankRow{
			Symbol:    sym,
			Name:      string(r.Name),
			ChangePct: float64(r.ChangeRatio),
			MainNet:   mainY,
		})
		if len(out.Rows) >= top {
			break
		}
	}
	if dir == FlowIn {
		sort.Slice(out.Rows, func(i, j int) bool { return out.Rows[i].MainNet > out.Rows[j].MainNet })
	} else {
		sort.Slice(out.Rows, func(i, j int) bool { return out.Rows[i].MainNet < out.Rows[j].MainNet })
	}
	return out, nil
}
