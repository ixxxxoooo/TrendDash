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
