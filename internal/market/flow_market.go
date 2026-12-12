package market

import (
	"context"
	"encoding/json"
	"time"
)

const marketFlowLimitNote = "新浪行业板块接口仅提供 netamount,无全市场超大/大/中/小分档;近 5 日全市场序列暂无统一接口"

func (c *sinaClient) fetchMarketFlow(ctx context.Context, now time.Time) (MarketFlow, error) {
	rows, err := c.fetchAllIndustry(ctx)
	if err != nil {
		return MarketFlow{}, err
	}
	var sum float64
	for _, r := range rows {
		sum += float64(r.NetAmount)
	}
	return MarketFlow{
		MainNet:     yuanToYi(sum),
		Tiers:       FlowTiers{},
		MainSeries5: nil,
		LimitNote:   marketFlowLimitNote,
		UpdatedAt:   now,
	}, nil
}

func (c *sinaClient) fetchAllIndustry(ctx context.Context) ([]mfSectorRow, error) {
	u := moneyURL("MoneyFlow.ssl_bkzj_bk", "fenlei=0&day=1")
	raw, err := c.http.Get(ctx, u, nil)
	if err != nil {
		return nil, err
	}
	var rows []mfSectorRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}
