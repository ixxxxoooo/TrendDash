package data

import (
	"context"
	"sync"
	"testing"
)

// 演示路由会被调度器的多个循环并发调用,必须并发安全。
func TestDemoRouterConcurrent(t *testing.T) {
	r := NewDemoRouter()
	syms := []Symbol{{MarketSH, "600519"}, {MarketSH, "000001"}}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = r.Quotes(context.Background(), syms)
			_, _ = r.Minute(context.Background(), syms[0])
			_, _ = r.KLine(context.Background(), syms[0], PeriodDay)
		}()
	}
	wg.Wait()
}
