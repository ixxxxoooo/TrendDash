package lhb

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestLiveLHB(t *testing.T) {
	if os.Getenv("TRENDDASH_LIVE") != "1" {
		t.Skip("需 TRENDDASH_LIVE=1")
	}
	http := data.NewNetHTTPClient(20 * time.Second)
	c := NewClient(http)
	ctx := context.Background()

	dates, err := c.Dates(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("有数据交易日(前几条): %v", dates)
	if len(dates) == 0 {
		t.Fatal("无交易日")
	}
	day, err := c.Day(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("最近交易日 %s 源=%s 条目=%d", day.Date, day.Source, len(day.Entries))
	if len(day.Entries) == 0 {
		t.Fatal("榜单为空")
	}
	e0 := day.Entries[0]
	t.Logf("样例: %s %s 净买(万)=%.2f 原因=%s", e0.Code, e0.Name, e0.NetBuy, e0.Reason)

	ent, err := c.DetailReason(ctx, e0.Code, day.Date, e0.Reason)
	if err != nil {
		t.Fatal(err)
	}
	if len(ent.Buyers) == 0 && len(ent.Sellers) == 0 {
		t.Fatal("席位为空")
	}
	t.Logf("席位: 买 %d 卖 %d 机构=%v", len(ent.Buyers), len(ent.Sellers), ent.HasInstitution)
}
