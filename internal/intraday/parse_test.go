package intraday

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func mustSym(t *testing.T, full string) data.Symbol {
	t.Helper()
	sym, ok := data.ParseSymbol(full)
	if !ok {
		t.Fatalf("非法代码 %s", full)
	}
	return sym
}

func fixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("testdata", name)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseFiveDay累计差分与竞价(t *testing.T) {
	sym := mustSym(t, "sh600519")
	fd, err := ParseFiveDay(fixtureBytes(t, "tencent_five_day.json"), sym)
	if err != nil {
		t.Fatal(err)
	}
	if len(fd.Days) != 2 || fd.Days[0].Date >= fd.Days[1].Date {
		t.Fatalf("日期应升序 %+v", fd.Days)
	}
	if fd.Source != data.ProviderTencent {
		t.Fatal(fd.Source)
	}
	last := fd.Days[1]
	if last.PrevClose != 1525.52 {
		t.Fatalf("昨收 %v", last.PrevClose)
	}
	if last.Auction == nil || last.Auction.Open != 1538.68 || last.Auction.Volume != 866 {
		t.Fatalf("竞价 %+v", last.Auction)
	}
	if math.Abs(last.Auction.Amount-133249688) > 0.01 {
		t.Fatalf("竞价额 %v", last.Auction.Amount)
	}
	if last.Bars[0].Index != 0 || last.Bars[0].Volume != 0 || last.Bars[0].Price != 1538.68 {
		t.Fatalf("9:30 栏 %+v", last.Bars[0])
	}
	var bar931 *data.MinuteBar
	for i := range last.Bars {
		if last.Bars[i].Index == 1 {
			bar931 = &last.Bars[i]
			break
		}
	}
	if bar931 == nil || bar931.Volume != 1157 { // 2023-866
		t.Fatalf("9:31 量 %+v", bar931)
	}
	if bar931.AvgPrice == nil {
		t.Fatal("个股应有均价")
	}
	if math.Abs(last.Auction.GapPct-(1538.68-1525.52)/1525.52*100) > 0.01 {
		t.Fatalf("高开幅度 %v", last.Auction.GapPct)
	}
	expectRatio := 133249688.0 / 4424937373.56 * 100
	if math.Abs(last.Auction.Ratio-expectRatio) > 0.05 {
		t.Fatalf("竞价占比 %v 期望约 %v", last.Auction.Ratio, expectRatio)
	}
}

func TestParseFiveDay指数无均价(t *testing.T) {
	body := fixtureBytes(t, "tencent_five_day.json")
	var root map[string]any
	if err := json.Unmarshal(body, &root); err != nil {
		t.Fatal(err)
	}
	dataNode := root["data"].(map[string]any)
	node := dataNode["sh600519"].(map[string]any)
	dataNode["sh000001"] = node
	delete(dataNode, "sh600519")
	raw, _ := json.Marshal(root)
	sym := mustSym(t, "sh000001")
	fd, err := ParseFiveDay(raw, sym)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range fd.Days[len(fd.Days)-1].Bars {
		if b.AvgPrice != nil {
			t.Fatalf("指数不应有均价 %+v", b)
		}
	}
}

func TestParseFiveDay期货不支持(t *testing.T) {
	sym := data.Symbol{Market: data.MarketFuture, Code: "113.cum"}
	_, err := ParseFiveDay(fixtureBytes(t, "tencent_five_day.json"), sym)
	if err != data.ErrUnsupported {
		t.Fatal(err)
	}
}

func TestAuctionGapPct(t *testing.T) {
	auc := &Auction{Open: 110, Volume: 1, Amount: 1000}
	fd := DayMinutes{Date: "20260101", PrevClose: 100, Auction: auc}
	auction, _, _, _ := parseDayLines([]string{"0930 110.00 10 1000.00"}, fd.Date, false, fd.PrevClose, 0)
	if auction == nil || math.Abs(auction.GapPct-10) > 1e-6 {
		t.Fatalf("%+v", auction)
	}
}
