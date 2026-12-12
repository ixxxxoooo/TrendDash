package core

import (
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

// 集合竞价 09:15–09:25 仍应按交易时段轮询行情(供 Recorder 采样)。
func TestDecide集合竞价时段轮询(t *testing.T) {
	c := NewTradingClock()
	preOpen := time.Date(2026, 10, 16, 9, 20, 0, 0, chinatime.Zone)
	d := Decide(preOpen, c, false, true, false, 5, false, false)
	if !d.Poll {
		t.Fatalf("09:20 应 Poll=true,得 %+v", d)
	}
	if d.Wait != 5*time.Second {
		t.Fatalf("期望 5s 间隔,得 %v", d.Wait)
	}
}
