package lhb

import (
	"os"
	"path/filepath"
	"testing"
)

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseSinaDayHTML(t *testing.T) {
	html := string(readTestdata(t, "sina_day_fragment.html"))
	entries, err := parseSinaDayHTML(html, "2025-12-11")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) < 3 {
		t.Fatalf("期望至少 3 条, got %d", len(entries))
	}
	var zte, f1, f2 *Entry
	for i := range entries {
		e := &entries[i]
		switch {
		case e.Code == "000063" && e.ListKind == "02":
			zte = e
		case e.Code == "000890" && e.ListKind == "05":
			f1 = e
		case e.Code == "000890" && e.ListKind == "03":
			f2 = e
		}
	}
	if zte == nil || zte.Close != 37.82 || zte.ChangePct != -9.99 {
		t.Fatalf("000063 解析异常: %+v", zte)
	}
	if v := zte.TurnoverAmount; v < 349700 || v > 349701 {
		t.Fatalf("成交额万元: %v", v)
	}
	if f1 == nil || f2 == nil {
		t.Fatal("000890 两条应区分 listKind")
	}
	if f2.TurnoverAmount != 0 {
		t.Fatalf("-- 成交额应为 0, got %v", f2.TurnoverAmount)
	}
}

func TestParseSinaSeatJSONP(t *testing.T) {
	buyers, sellers, err := parseSinaSeatJSONP(readTestdata(t, "sina_seats.jsonp"))
	if err != nil {
		t.Fatal(err)
	}
	if len(buyers) != 2 || len(sellers) != 1 {
		t.Fatalf("席位数量 buyers=%d sellers=%d", len(buyers), len(sellers))
	}
	if !buyers[0].Institution || !buyers[1].Hot {
		t.Fatalf("机构/游资标记: %+v %+v", buyers[0], buyers[1])
	}
}

func TestParseWan(t *testing.T) {
	cases := map[string]float64{
		"1.2亿": 12000, "34.97亿": 349700, "4293.37万": 4293.37,
		"--": 0, "12,345.67": 12345.67,
	}
	for s, want := range cases {
		if want == 0 {
			if _, ok := parseWan(s); ok {
				t.Fatalf("%s 应无效", s)
			}
			continue
		}
		v, ok := parseWan(s)
		if !ok || diff(v, want) > 0.01 {
			t.Fatalf("%s => %v ok=%v want %v", s, v, ok, want)
		}
	}
}

func TestParseBrokenHTMLReturnsError(t *testing.T) {
	_, err := parseSinaDayHTML("<html>hello</html>", "2025-12-11")
	if err == nil {
		t.Fatal("应返回结构错误")
	}
}

func TestParseJqkaFragment(t *testing.T) {
	html := string(readTestdata(t, "jqka_report_fragment.html"))
	entries, enrich, err := parseJqkaReportHTML(html, "2025-12-11")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].NetBuy > -26000 || entries[0].NetBuy < -26500 {
		t.Fatalf("列表净买: %+v", entries[0])
	}
	buyers, sellers, _, _, _, ok := parseJqkaSeatsFromStockCont(html, "000063_4")
	if !ok || len(buyers) != 1 || !buyers[0].Institution {
		t.Fatalf("席位: ok=%v buyers=%v", ok, buyers)
	}
	_ = enrich
	_ = sellers
}

func diff(a, b float64) float64 {
	if a > b {
		return a - b
	}
	return b - a
}
