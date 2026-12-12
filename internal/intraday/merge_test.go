package intraday

import (
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestFiveDayMerge(t *testing.T) {
	sym := mustSym(t, "sh600519")
	fd := FiveDay{
		Symbol: sym,
		Days: []DayMinutes{
			{Date: "20261210", PrevClose: 1523, Bars: []data.MinuteBar{{Index: 1, Price: 1500}}},
			{Date: "20261211", PrevClose: 1525.52, Bars: []data.MinuteBar{{Index: 1, Price: 1530}}, Auction: &Auction{Open: 1538}},
		},
		Source: data.ProviderTencent,
	}
	today := data.MinuteSeries{
		Symbol: sym, Date: "20261211", PrevClose: 1525.52, Source: data.ProviderSina,
		Bars: []data.MinuteBar{{Index: 0, Price: 1539, Volume: 0}, {Index: 5, Price: 1542, Volume: 100}},
	}
	out := fd.Merge(today)
	if len(out.Days) != 2 {
		t.Fatalf("%d", len(out.Days))
	}
	last := out.Days[1]
	if last.Bars[len(last.Bars)-1].Index != 5 || last.Bars[len(last.Bars)-1].Price != 1542 {
		t.Fatalf("%+v", last.Bars)
	}
	if last.Auction == nil || last.Auction.Open != 1538 {
		t.Fatal("应保留原竞价结果")
	}
	today.Date = "20261212"
	out2 := fd.Merge(today)
	if out2.Days[len(out2.Days)-1].Date != "20261212" {
		t.Fatal(out2.Days)
	}
}
