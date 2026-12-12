package market

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

type limitPoolFakeHTTP struct{}

func hqPageNum(url string) int {
	i := strings.Index(url, "page=")
	if i < 0 {
		return 0
	}
	n := 0
	for _, c := range url[i+5:] {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func (limitPoolFakeHTTP) Get(_ context.Context, url string, _ map[string]string) ([]byte, error) {
	if strings.Contains(url, "Market_Center.getHQNodeData") {
		if hqPageNum(url) != 1 {
			return []byte("[]"), nil
		}
		return []byte(`[{"symbol":"sh600519","code":"600519","name":"涨停测","trade":"110.00","settlement":"100.00","high":"110.00","low":"105.00","changepercent":10.0,"volume":1000,"amount":200000000,"turnoverratio":5.5}]`), nil
	}
	return nil, context.Canceled
}

func TestLimitPoolsService复用广度抓取(t *testing.T) {
	svc := NewService(limitPoolFakeHTTP{}, func() time.Time {
		return time.Date(2026, 10, 16, 10, 15, 0, 0, time.FixedZone("CST", 8*3600))
	})
	p, err := svc.LimitPools(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Up) != 1 || p.Up[0].Name != "涨停测" {
		t.Fatalf("涨停池 %+v", p.Up)
	}
}

func ql(sym, name string, trade, prev, high, low, pct float64, vol int64, amountY, turn float64) quoteLite {
	s, _ := data.ParseSymbol(sym)
	return quoteLite{
		Sym: s, Name: name, Trade: trade, Prev: prev, High: high, Low: low,
		Pct: pct, Volume: vol, AmountY: amountY, TurnoverPct: turn, Board: classifyBoard(s),
	}
}

func Test涨跌停池划分(t *testing.T) {
	rows := []quoteLite{
		ql("sh600000", "浦发", 11.00, 10.00, 11.00, 10.50, 10.0, 1000, 2e8, 5.0),                            // 涨停
		ql("sz000001", "平安", 9.00, 10.00, 9.00, 8.80, -10.0, 1000, 1e8, 3.0),                              // 跌停
		ql("sz000002", "万科", 10.80, 10.00, 11.00, 10.60, 8.0, 2000, 3e8, 7.0),                             // 炸板:高触 11 现 10.8
		ql("sz000003", "国华", 10.50, 10.00, 10.60, 10.40, 5.0, 500, 5e7, 1.0),                              // 普通
		{Sym: data.Symbol{Market: data.MarketSZ, Code: "000004"}, Trade: 0, Prev: 10, Board: BoardSZMain}, // 停牌
	}
	ts := time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)
	p := BuildLimitPools(rows, ts)
	if len(p.Up) != 1 || p.Up[0].Full != "sh600000" {
		t.Fatalf("涨停池: %+v", p.Up)
	}
	if len(p.Down) != 1 || p.Down[0].Full != "sz000001" {
		t.Fatalf("跌停池: %+v", p.Down)
	}
	if len(p.Blast) != 1 || p.Blast[0].Full != "sz000002" {
		t.Fatalf("炸板池: %+v", p.Blast)
	}
	if p.Stats.LimitUp != 1 || p.Stats.LimitDown != 1 || p.Stats.Blast != 1 {
		t.Fatalf("统计: %+v", p.Stats)
	}
	if p.Stats.SealRate < 49.9 || p.Stats.SealRate > 50.1 {
		t.Fatalf("封板率=%.2f want 50", p.Stats.SealRate)
	}
	if p.Stats.MaxConsecutive != 0 {
		t.Fatalf("不应伪造连板数据")
	}
}

func Test涨停仍为封板不计炸板(t *testing.T) {
	rows := []quoteLite{
		ql("sh600001", "测试", 11.00, 10.00, 11.00, 10.90, 10.0, 100, 1e8, 2),
	}
	p := BuildLimitPools(rows, time.Now())
	if len(p.Up) != 1 || len(p.Blast) != 0 {
		t.Fatalf("封板不应进炸板 up=%d blast=%d", len(p.Up), len(p.Blast))
	}
}

func Test炸板创业板20pct(t *testing.T) {
	rows := []quoteLite{
		ql("sz300001", "特锐德", 11.50, 10.00, 12.00, 11.00, 15.0, 100, 1e8, 4),
	}
	p := BuildLimitPools(rows, time.Now())
	if len(p.Blast) != 1 {
		t.Fatalf("创业板触及 12 未封应算炸板, blast=%d", len(p.Blast))
	}
}
