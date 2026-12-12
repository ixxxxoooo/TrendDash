package market

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestLive市场接口(t *testing.T) {
	if os.Getenv("TRENDDASH_LIVE") != "1" {
		t.Skip("需 TRENDDASH_LIVE=1")
	}
	h := data.NewNetHTTPClient(30 * time.Second)
	svc := NewService(h, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	b, err := svc.Breadth(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if b.Total < 5000 {
		t.Fatalf("全市场总数过少: %d", b.Total)
	}
	if b.Up+b.Down+b.Flat != b.Total {
		t.Fatalf("涨跌平之和 %d != %d", b.Up+b.Down+b.Flat, b.Total)
	}
	t.Logf("广度 total=%d up=%d down=%d flat=%d suspended=%d limit↑%d limit↓%d",
		b.Total, b.Up, b.Down, b.Flat, b.Suspended, b.LimitUp, b.LimitDown)

	sym, _ := data.ParseSymbol("sh600519")
	sf, err := svc.StockFlow(ctx, sym)
	if err != nil {
		t.Fatal(err)
	}
	if sf.Today.MainNet() == 0 && sf.Turnover == 0 {
		t.Fatal("个股资金流为空")
	}

	sec, err := svc.SectorFlows(ctx, SectorConcept, FlowIn, 3)
	if err != nil || len(sec.Rows) == 0 {
		t.Fatalf("概念榜: %v %v", err, sec.Rows)
	}

	rk, err := svc.StockFlowRank(ctx, FlowIn, 6)
	if err != nil || len(rk.Rows) == 0 {
		t.Fatal(err)
	}
	for _, row := range rk.Rows {
		if IsETFForRank(row.Symbol) {
			t.Fatalf("榜单未过滤 ETF: %s", row.Symbol.Full())
		}
	}
}
