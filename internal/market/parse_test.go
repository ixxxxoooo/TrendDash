package market

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func Test解析zjlrqs与lscjfb夹具(t *testing.T) {
	dir := filepath.Join("testdata")
	zraw, err := os.ReadFile(filepath.Join(dir, "zjlrqs_600519.json"))
	if err != nil {
		t.Fatal(err)
	}
	var zj []mfTrendRow
	if err := json.Unmarshal(zraw, &zj); err != nil || len(zj) == 0 {
		t.Fatal(err)
	}
	lraw, err := os.ReadFile(filepath.Join(dir, "lscjfb_600519_tail.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lj []mfDistRow
	if err := json.Unmarshal(lraw, &lj); err != nil || len(lj) == 0 {
		t.Fatal(err)
	}
	last := lj[len(lj)-1]
	sum := float64(last.R0Net) + float64(last.R1Net) + float64(last.R2Net) + float64(last.R3Net)
	if abs(sum-float64(last.NetAmount)) > 1 {
		t.Fatalf("分档之和 %.2f != 总净额 %.2f", sum, last.NetAmount)
	}
}

func Test解析板块与榜单夹具(t *testing.T) {
	dir := "testdata"
	for _, name := range []string{"sector_ind.json", "sector_con.json"} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		var rows []mfSectorRow
		if err := json.Unmarshal(raw, &rows); err != nil || len(rows) == 0 {
			t.Fatalf("%s: %v", name, err)
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, "stock_rank_in.json"))
	if err != nil {
		t.Fatal(err)
	}
	var ranks []mfStockRankRow
	if err := json.Unmarshal(raw, &ranks); err != nil {
		t.Fatal(err)
	}
	var etf, stock int
	for _, r := range ranks {
		sym, ok := data.ParseSymbol(r.Symbol)
		if !ok {
			continue
		}
		if IsETFForRank(sym) {
			etf++
		} else {
			stock++
		}
	}
	if etf == 0 {
		t.Fatal("夹具应含 ETF 便于过滤测试")
	}
}
