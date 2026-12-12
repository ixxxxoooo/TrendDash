package history

import (
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestMergeBars(t *testing.T) {
	old := []data.KLineBar{
		{Date: "2025-01-02", Open: 1, Close: 2, High: 3, Low: 1},
		{Date: "2025-01-03", Open: 2, Close: 3, High: 4, Low: 2},
	}
	fresh := []data.KLineBar{
		{Date: "2025-01-03", Open: 9, Close: 9, High: 9, Low: 9},
		{Date: "2025-01-06", Open: 1, Close: 1, High: 1, Low: 1},
	}
	out := MergeBars(old, fresh)
	if len(out) != 3 || out[1].Close != 9 || out[2].Date == "2025-01-03" {
		t.Fatalf("%+v", out)
	}
}

func TestMergeSeries(t *testing.T) {
	sym := mustSym(t, "fu113.cum")
	local := data.KLineSeries{
		Symbol: sym, Period: data.PeriodDay,
		Bars: []data.KLineBar{{Date: "2025-01-01", Close: 1}},
	}
	fresh := data.KLineSeries{
		Bars:   []data.KLineBar{{Date: "2025-01-02", Close: 2}},
		Source: data.ProviderTencent,
	}
	out := MergeSeries(sym, data.PeriodDay, fresh)
	if len(out.Bars) != 1 || out.Bars[0].Date != "2025-01-02" {
		t.Fatal(out.Bars)
	}
	out2 := mergeSeries(sym, data.PeriodDay, local, fresh)
	if len(out2.Bars) != 2 {
		t.Fatal(out2.Bars)
	}
}
