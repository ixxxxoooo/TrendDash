package market

import (
	"context"
	"encoding/json"
	"net/url"
	"sort"
	"time"
)

func sectorFenlei(k SectorKind) string {
	if k == SectorConcept {
		return "1"
	}
	return "0"
}

func (c *sinaClient) fetchSectorFlows(ctx context.Context, kind SectorKind, dir FlowDirection, top int, now time.Time) (SectorFlows, error) {
	if top <= 0 {
		top = 6
	}
	q := url.Values{
		"fenlei": {sectorFenlei(kind)},
		"day":    {"1"},
	}
	u := moneyURL("MoneyFlow.ssl_bkzj_bk", q.Encode())
	raw, err := c.http.Get(ctx, u, nil)
	if err != nil {
		return SectorFlows{}, err
	}
	var rows []mfSectorRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return SectorFlows{}, err
	}
	type item struct {
		row mfSectorRow
		net float64
	}
	list := make([]item, 0, len(rows))
	for _, r := range rows {
		net := float64(r.NetAmount)
		list = append(list, item{row: r, net: net})
	}
	if dir == FlowIn {
		sort.Slice(list, func(i, j int) bool { return list[i].net > list[j].net })
	} else {
		sort.Slice(list, func(i, j int) bool { return list[i].net < list[j].net })
	}
	if top > len(list) {
		top = len(list)
	}
	out := SectorFlows{Kind: kind, Direction: dir, UpdatedAt: now}
	for i := 0; i < top; i++ {
		r := list[i].row
		out.Rows = append(out.Rows, SectorFlowRow{
			Name:      string(r.Name),
			ChangePct: float64(r.AvgChangeRatio),
			MainNet:   yuanToYi(float64(r.NetAmount)),
		})
	}
	return out, nil
}
