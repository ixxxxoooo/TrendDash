//go:build live

package data

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestLive行情冒烟(t *testing.T) {
	r := NewDefaultRouter()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cases := []struct {
		name string
		sym  Symbol
	}{
		{"上证指数", mustSym(t, "sh000001")},
		{"贵州茅台", mustSym(t, "sh600519")},
		{"纽约金", mustSym(t, "fu101.GC00Y")},
		{"道琼斯", mustSym(t, "fu100.DJIA")},
	}
	for _, tc := range cases {
		t.Run(tc.name+"行情", func(t *testing.T) {
			start := time.Now()
			q, err := r.Quotes(ctx, []Symbol{tc.sym})
			fmt.Printf("[行情] %s 源=%s 耗时=%v err=%v\n", tc.name, q.Provider, time.Since(start), err)
			if err == nil && len(q.Value) > 0 {
				fmt.Printf("  价格=%.4f 昨收=%.4f 有效=%v\n", q.Value[0].Price, q.Value[0].PrevClose, q.Value[0].IsValid())
			}
		})
		t.Run(tc.name+"分时", func(t *testing.T) {
			start := time.Now()
			m, err := r.Minute(ctx, tc.sym)
			fmt.Printf("[分时] %s 源=%s 根数=%d 耗时=%v err=%v\n", tc.name, m.Provider, len(m.Value.Bars), time.Since(start), err)
		})
		if !tc.sym.IsFuture() || tc.sym.Code != "101.GC00Y" {
			t.Run(tc.name+"日K", func(t *testing.T) {
				start := time.Now()
				k, err := r.KLine(ctx, tc.sym, PeriodDay)
				fmt.Printf("[日K] %s 源=%s 根数=%d 耗时=%v err=%v\n", tc.name, k.Provider, len(k.Value.Bars), time.Since(start), err)
			})
		}
	}
	t.Run("搜索茅台", func(t *testing.T) {
		start := time.Now()
		s, err := r.Search(ctx, "茅台")
		fmt.Printf("[搜索] 源=%s 条数=%d 耗时=%v err=%v\n", s.Provider, len(s.Value), time.Since(start), err)
	})
	for _, id := range AllProviders {
		st := r.Statuses()
		for _, x := range st {
			if x.ID == id {
				fmt.Printf("[状态] %s 延迟EWMA=%v 成功率=%.2f 熔断=%s 总请求=%d\n",
					id, x.EWMALatency, x.SuccessRate, x.Breaker, x.TotalRequest)
			}
		}
	}
}
