package history

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestLiveJQKAAndTencent(t *testing.T) {
	if os.Getenv("TRENDDASH_LIVE") != "1" {
		t.Skip("需 TRENDDASH_LIVE=1")
	}
	http := data.NewNetHTTPClient(15 * time.Second)
	dir := t.TempDir()
	s := NewService(Options{
		Dir: dir, HTTP: http, MinGap: time.Second, RefreshAge: time.Minute,
	})
	ctx := context.Background()
	cases := []struct {
		full string
		name string
	}{
		{"sh600519", "个股"},
		{"sh510300", "ETF"},
		{"sh000001", "上证指数"},
		{"sz399006", "创业板指"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sym := mustSym(t, tc.full)
			if err := s.Sync(ctx, sym, true); err != nil {
				t.Logf("Sync 错误(可部分成功): %v", err)
			}
			ser, err := s.Series(ctx, sym, data.PeriodDay, data.AdjustQFQ)
			if err != nil {
				t.Fatal(err)
			}
			if len(ser.Bars) < 200 {
				t.Fatalf("根数过少 %d", len(ser.Bars))
			}
			// 探测同花顺前缀
			id := jqkaLineID(sym)
			t.Logf("%s jqka=%s count=%d source=%s", tc.full, id, len(ser.Bars), ser.Source)
		})
	}
	// 腾讯分页抽测
	sym := mustSym(t, "sh600519")
	_, partial, err := fetchTencentBackfill(ctx, http, sym, time.Now(), tencentFetchOpts{minGap: time.Second}, nil)
	if err != nil {
		t.Log("腾讯回填", err, "partial", partial)
	}
	none, qfq, err := fetchTencentIncremental(ctx, http, sym, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(none) == 0 || len(qfq) == 0 {
		t.Fatal("增量为空")
	}
	t.Logf("增量 none=%d qfq=%d", len(none), len(qfq))
	_ = strings.Contains
}
