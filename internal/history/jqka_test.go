package history

import (
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func TestDecodeJQKAFromFixture(t *testing.T) {
	body := fixtureBytes(t, "jqka_600519_tail.js")
	p, err := parseJQKAJSONP(body)
	if err != nil {
		t.Fatal(err)
	}
	st, err := decodeJQKA(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Dates) != p.Total {
		t.Fatalf("根数 %d want %d", len(st.Dates), p.Total)
	}
	if st.Dates[0] != "2024-11-01" {
		t.Fatalf("首日 %s", st.Dates[0])
	}
	// 跨年
	var cross bool
	for _, d := range st.Dates {
		if d >= "2025-01-02" && d <= "2025-01-10" {
			cross = true
		}
	}
	if !cross {
		t.Fatal("缺跨年日期")
	}
	i := len(st.Dates) - 1
	if st.Close[i] <= 0 || st.High[i] < st.Low[i] {
		t.Fatal("末根 OHLC 非法")
	}
	if st.Volume[i] < 0 {
		t.Fatal("成交量非法")
	}
}

func TestJQKAID(t *testing.T) {
	if jqkaLineID(mustSym(t, "sh000001")) != "hs_1A0001" {
		t.Fatal("上证应用 1A0001")
	}
	if jqkaLineID(mustSym(t, "sh600519")) != "hs_600519" {
		t.Fatal("个股前缀")
	}
	_ = data.ProviderTencent
}
