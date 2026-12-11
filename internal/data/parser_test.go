package data

import (
	"math"
	"testing"
)

func Test腾讯行情解析(t *testing.T) {
	quotes := parseTencentQuotes(fixtureText(t, "tencent_quote.txt"))
	if len(quotes) != 3 {
		t.Fatalf("期望 3 条,得 %d", len(quotes))
	}
	var moutai *Quote
	for i := range quotes {
		if quotes[i].Symbol.Full() == "sh600519" {
			moutai = &quotes[i]
		}
	}
	if moutai == nil {
		t.Fatal("缺少贵州茅台")
	}
	if moutai.Name != "贵州茅台" || moutai.Price != 1312.97 || moutai.PrevClose != 1286.00 {
		t.Fatalf("字段不符 %+v", moutai)
	}
	if len(moutai.Bids) != 5 || len(moutai.Asks) != 5 {
		t.Fatal("五档不全")
	}
	if moutai.Trend() != TrendUp {
		t.Fatal("应上涨")
	}
}

func Test腾讯分时(t *testing.T) {
	sym := mustSym(t, "sh600519")
	series, err := parseTencentMinute(fixtureBytes(t, "tencent_minute.json"), sym)
	if err != nil {
		t.Fatal(err)
	}
	if series.PrevClose != 1286.00 || series.Date != "20261015" {
		t.Fatalf("%+v", series)
	}
	if series.Bars[0].Index != 0 || series.Bars[0].Volume != 357 {
		t.Fatalf("首根不符 %+v", series.Bars[0])
	}
}

func Test腾讯搜索(t *testing.T) {
	r := parseTencentSearch(fixtureText(t, "tencent_search.txt"))
	if len(r) != 1 || r[0].Pinyin != "GZMT" {
		t.Fatalf("%+v", r)
	}
}

func Test新浪行情(t *testing.T) {
	quotes := parseSinaQuotes(fixtureText(t, "sina_quote.txt"))
	if len(quotes) != 2 {
		t.Fatal(quotes)
	}
	for i := range quotes {
		if quotes[i].Symbol.Full() == "sh600519" {
			if math.Abs(quotes[i].Volume-57677.22) > 0.01 {
				t.Fatalf("成交量 %v", quotes[i].Volume)
			}
		}
	}
}

func Test东财行情与停牌(t *testing.T) {
	req := []Symbol{mustSym(t, "sh600519"), mustSym(t, "sz000001")}
	q, err := parseEastmoneyQuotes(fixtureBytes(t, "em_quote.json"), req)
	if err != nil || len(q) != 2 {
		t.Fatal(err, len(q))
	}
	suspend := `{"data":{"diff":[{"f2":"-","f12":"830799","f13":0,"f14":"某北交所","f18":34.28}]}}`
	q2, err := parseEastmoneyQuotes([]byte(suspend), []Symbol{mustSym(t, "bj830799")})
	if err != nil || q2[0].Price != 34.28 {
		t.Fatal(q2, err)
	}
}

func Test东财分时(t *testing.T) {
	sym := mustSym(t, "sh600519")
	s, err := parseEastmoneyMinute(fixtureBytes(t, "em_trends.json"), sym)
	if err != nil || s.PrevClose != 1286.0 || len(s.Bars) < 200 {
		t.Fatal(err, len(s.Bars))
	}
}

func Test东财搜索(t *testing.T) {
	r, err := parseEastmoneySearch(fixtureBytes(t, "em_search.json"))
	if err != nil || len(r) != 1 || r[0].Pinyin != "GZMT" {
		t.Fatal(err, r)
	}
}
