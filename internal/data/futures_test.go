package data

import (
	"math"
	"testing"
)

func Test期货目录映射(t *testing.T) {
	if FuturesExchangeName("113.cum") != "上期所" {
		t.Fatal()
	}
	if m, ok := futuresSinaMapping("113.cum"); !ok || m.code != "nf_CU0" {
		t.Fatal(m)
	}
	if m, ok := futuresSinaMapping("101.HG00Y"); !ok || m.scale != 0.01 {
		t.Fatal(m)
	}
	if futuresNightEnd("cu", true) != 25*60 {
		t.Fatal()
	}
	if len(SearchFuturesCatalog("铜")) < 3 {
		t.Fatal()
	}
	seeds := FuturesGroupSeeds()
	if seeds[0].Name != "期货" {
		t.Fatal(seeds)
	}
}

func Test东财期货解析(t *testing.T) {
	req := []Symbol{
		mustSym(t, "fu113.cum"), mustSym(t, "fu114.jmm"),
		mustSym(t, "fu101.HG00Y"), mustSym(t, "fu115.ZCM"),
	}
	q, err := parseEastmoneyQuotes(fixtureBytes(t, "em_futures_quote.json"), req)
	if err != nil || len(q) != 4 {
		t.Fatal(err, len(q))
	}
	for i := range q {
		if q[i].Symbol.Code == "113.cum" && q[i].PrevClose != 109750 {
			t.Fatalf("%+v", q[i])
		}
	}
	sym := mustSym(t, "fu113.cum")
	series, err := parseEastmoneyFutureMinute(fixtureBytes(t, "em_futures_trends.json"), sym)
	if err != nil || series.Axis.Total() != 465 {
		t.Fatal(err, series.Axis.Total())
	}
}

func Test新浪期货解析(t *testing.T) {
	req := []Symbol{
		mustSym(t, "fu113.cum"), mustSym(t, "fu109.LCPT"),
		mustSym(t, "fu101.HG00Y"), mustSym(t, "fu100.N225"), mustSym(t, "fu115.ZCM"),
	}
	q := parseSinaFuturesQuotes(fixtureText(t, "sina_futures_quote.txt"), req)
	if len(q) != 4 {
		t.Fatalf("%d", len(q))
	}
	var hg *Quote
	for i := range q {
		if q[i].Symbol.Code == "101.HG00Y" {
			hg = &q[i]
		}
	}
	if hg == nil || math.Abs(hg.Price-6.54764) > 1e-5 {
		t.Fatal(hg)
	}
	sym := mustSym(t, "fu113.cum")
	series, err := parseSinaFuturesMinute(fixtureBytes(t, "sina_futures_minute.txt"), sym, "CU0")
	if err != nil || series.Axis.Total() != 465 {
		t.Fatal(err)
	}
}
