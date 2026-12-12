package market

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

const lscjfbPageSize = 30

func (c *sinaClient) fetchZJLRQS(ctx context.Context, sym data.Symbol) ([]mfTrendRow, error) {
	q := url.Values{"daima": {sym.Full()}}
	u := moneyURL("MoneyFlow.ssl_qsfx_zjlrqs", q.Encode())
	raw, err := c.http.Get(ctx, u, nil)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || mfErrorBody(raw) {
		return nil, nil
	}
	var rows []mfTrendRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, &data.InvalidDataError{Reason: "zjlrqs"}
	}
	return rows, nil
}

func (c *sinaClient) fetchLSCJFBPage(ctx context.Context, sym data.Symbol, page int) ([]mfDistRow, error) {
	q := url.Values{
		"daima": {sym.Full()},
		"page":  {fmt.Sprintf("%d", page)},
		"num":   {fmt.Sprintf("%d", lscjfbPageSize)},
	}
	u := moneyURL("MoneyFlow.ssl_qsfx_lscjfb", q.Encode())
	raw, err := c.http.Get(ctx, u, nil)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 || mfErrorBody(raw) {
		return nil, nil
	}
	var rows []mfDistRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, &data.InvalidDataError{Reason: "lscjfb"}
	}
	return rows, nil
}

func (c *sinaClient) findLastDistPage(ctx context.Context, sym data.Symbol) (int, error) {
	lo, hi := 1, 400
	last := 0
	for lo <= hi {
		mid := (lo + hi) / 2
		rows, err := c.fetchLSCJFBPage(ctx, sym, mid)
		if err != nil {
			return 0, err
		}
		if len(rows) > 0 {
			last = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if last == 0 {
		return 0, &data.InvalidDataError{Reason: "lscjfb 无数据"}
	}
	return last, nil
}

func (c *sinaClient) fetchDistRecent(ctx context.Context, sym data.Symbol) ([]mfDistRow, error) {
	last, err := c.findLastDistPage(ctx, sym)
	if err != nil {
		return nil, err
	}
	var out []mfDistRow
	for p := last - 1; p <= last; p++ {
		if p < 1 {
			continue
		}
		rows, err := c.fetchLSCJFBPage(ctx, sym, p)
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	return parseDateRowsDist(out), nil
}

func (c *sinaClient) fetchStockFlow(ctx context.Context, sym data.Symbol, now time.Time) (StockFlow, error) {
	if !SupportsStockFlow(sym) {
		return StockFlow{}, ErrUnsupported
	}
	trend, err := c.fetchZJLRQS(ctx, sym)
	if err != nil {
		return StockFlow{}, err
	}
	if len(trend) == 0 {
		return StockFlow{}, ErrUnsupported
	}
	distRows, err := c.fetchDistRecent(ctx, sym)
	if err != nil {
		return StockFlow{}, err
	}
	var today mfDistRow
	if len(distRows) > 0 {
		today = distRows[len(distRows)-1]
	}
	// 与 zjlrqs 最新交易日对齐
	latest := string(trend[0].OpenDate)
	if today.OpenDate != "" && today.OpenDate != latest {
		// 尝试在 dist 中找同一天
		found := false
		for i := len(distRows) - 1; i >= 0; i-- {
			if distRows[i].OpenDate == latest {
				today = distRows[i]
				found = true
				break
			}
		}
		if !found && len(distRows) > 0 {
			today = distRows[len(distRows)-1]
		}
	}
	tiers := tiersFromDist(today)
	turnover := float64(trend[0].Turnover)
	out := StockFlow{
		Symbol:       sym,
		Today:        tiers,
		Turnover:     turnover,
		MainPct:      mainPct(turnover, tiers.MainNet()),
		MainSeries5:  seriesMain(distRows, 5),
		MainSeries10: seriesMain(distRows, 10),
		UpdatedAt:    now,
	}
	return out, nil
}
