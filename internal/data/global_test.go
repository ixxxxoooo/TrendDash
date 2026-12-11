package data

import (
	"testing"
)

func Test全球指数腾讯解析(t *testing.T) {
	req := []Symbol{mustSym(t, "fu100.DJIA"), mustSym(t, "fu100.NDX"), mustSym(t, "fu100.SPX")}
	q := parseTencentGlobalQuotes(fixtureText(t, "tencent_us_quote.txt"), req)
	if len(q) != 3 {
		t.Fatal(len(q))
	}
	sym := mustSym(t, "fu100.DJIA")
	series, err := parseTencentUSMinute(fixtureBytes(t, "tencent_us_minute.json"), sym, "usDJI")
	if err != nil || series.Axis.Total() != 390 || len(series.Bars) != 45 {
		t.Fatal(err, series.Axis.Total(), len(series.Bars))
	}
}

func Test新浪全球与雅虎分时(t *testing.T) {
	req := []Symbol{mustSym(t, "fu100.DJIA"), mustSym(t, "fu100.KQ11"), mustSym(t, "fu122.XAU")}
	q := parseSinaFuturesQuotes(fixtureText(t, "sina_global_quote.txt"), req)
	if len(q) < 2 {
		t.Fatal(len(q))
	}
	xau := mustSym(t, "fu122.XAU")
	series, err := parseSinaGlobalFuturesMinute(fixtureBytes(t, "sina_global_minute.txt"), xau, 1)
	if err != nil || series.Axis.Total() != 1380 {
		t.Fatal(err, series.Axis.Total())
	}
	kospi := mustSym(t, "fu100.KS11")
	ys, err := parseYahooMinute(fixtureBytes(t, "yahoo_kospi_1m.json"), kospi)
	if err != nil || ys.Axis.Segments[0].Start != 9*60 {
		t.Fatal(err, ys.Axis)
	}
	gold := mustSym(t, "fu101.GC00Y")
	yg, err := parseYahooMinute(fixtureBytes(t, "yahoo_gold_1m.json"), gold)
	if err != nil || yg.Axis.Segments[0].Start != 12*60 {
		t.Fatal(err, yg.Axis)
	}
}

func Test雅虎量能尖峰丢弃(t *testing.T) {
	sym := mustSym(t, "fu100.KS11")
	raw := `{"chart":{"result":[{"meta":{"gmtoffset":32400,"regularMarketPrice":101,"chartPreviousClose":100,
"currentTradingPeriod":{"regular":{"start":1792108800,"end":1792130400}}},
"timestamp":[1792022400,1792022460,1792022520,1792022580,1792022640,1792022700,1792022760,1792022820,1792022880,1792022940,1792023000,1792023060,1792023120,1792023180,1792023240,1792023300,1792023360,1792023420,1792023480,1792023540,1792023600,1792023660,1792023720,1792023780,1792023840,1792023900,1792023960,1792024020,1792024080,1792024140,1792024200,1792024260,1792024320,1792024380,1792024440,1792024500,1792024560,1792024620,1792024680,1792024740],
"indicators":{"quote":[{"close":[100,100.1,100.2,100.3,100.4,100.5,100.6,100.7,100.8,100.9,101,101.1,101.2,101.3,101.4,101.5,101.6,101.7,101.8,101.9,102,102.1,102.2,102.3,102.4,102.5,102.6,102.7,102.8,102.9,103,103.1,103.2,103.3,103.4,103.5,103.6,103.7,103.8,103.9],
"volume":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,900000]}]}}],"error":null}}`
	s, err := parseYahooMinute([]byte(raw), sym)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range s.Bars {
		if b.Volume != 0 {
			t.Fatal(b.Volume)
		}
	}
}
