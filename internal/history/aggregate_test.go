package history

import (
	"math"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestAggregateWeekMonth(t *testing.T) {
	bars := []data.KLineBar{
		{Date: "2025-01-02", Open: 10, Close: 11, High: 12, Low: 9, Volume: 1},
		{Date: "2025-01-03", Open: 11, Close: 12, High: 13, Low: 10, Volume: 2},
		{Date: "2025-01-06", Open: 12, Close: 13, High: 14, Low: 11, Volume: 3},
	}
	w := aggregateKLine(bars, data.PeriodWeek)
	if len(w) != 2 || w[0].Open != 10 || w[0].Close != 12 || w[1].Date != "2025-01-06" {
		t.Fatalf("周K %+v", w)
	}
	m := aggregateKLine(bars, data.PeriodMonth)
	if len(m) != 1 || math.Abs(m[0].Volume-6) > 1e-9 {
		t.Fatalf("月K %+v", m)
	}
	day := &dayStore{
		Dates:  []string{"2025-01-02"},
		Open:   []float64{10},
		High:   []float64{12},
		Low:    []float64{9},
		Close:  []float64{11},
		Volume: []float64{1},
		Factor: []float64{2},
	}
	adj := barsWithAdjust(day, data.AdjustQFQ)
	if adj[0].Close != 22 {
		t.Fatal(adj[0].Close)
	}
}
