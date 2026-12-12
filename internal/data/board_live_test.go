package data

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestLive看板预置行情(t *testing.T) {
	if os.Getenv("TRENDDASH_LIVE") != "1" {
		t.Skip("需 TRENDDASH_LIVE=1")
	}
	r := NewDefaultRouter()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	type row struct {
		id, group string
	}
	var cases []row
	for _, p := range BoardAIndexPresets() {
		cases = append(cases, row{p.ID, "A股"})
	}
	for _, p := range BoardGlobalPresets() {
		cases = append(cases, row{p.ID, "全球"})
	}
	for _, p := range BoardCommodityPresets() {
		cases = append(cases, row{p.ID, "大宗"})
	}

	var okN, failN int
	for _, tc := range cases {
		sym, _ := ParseSymbol(tc.id)
		name := tc.id
		t.Run(tc.id, func(t *testing.T) {
			start := time.Now()
			q, err := r.Quotes(ctx, []Symbol{sym})
			if err != nil || len(q.Value) == 0 || !q.Value[0].IsValid() {
				failN++
				t.Logf("FAIL %s (%s) err=%v 耗时=%v", name, tc.group, err, time.Since(start))
				return
			}
			okN++
			v := q.Value[0]
			t.Logf("OK %s 源=%s 价=%.4f 昨收=%.4f 耗时=%v", name, q.Provider, v.Price, v.PrevClose, time.Since(start))
		})
	}
	fmt.Printf("\n[看板预置行情] 成功=%d 失败=%d 合计=%d\n", okN, failN, len(cases))
}
