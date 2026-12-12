package market

import (
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func q(sym, name string, trade, prev, pct float64, vol int64) quoteLite {
	s, _ := data.ParseSymbol(sym)
	return quoteLite{Sym: s, Name: name, Trade: trade, Prev: prev, Pct: pct, Volume: vol, AmountY: 1e8, Board: classifyBoard(s)}
}

func Test涨跌停与分布(t *testing.T) {
	rows := []quoteLite{
		q("sh600000", "浦发银行", 11.00, 10.00, 10.0, 1000),                                                                      // 主板涨停
		q("sz300001", "特锐德", 12.00, 10.00, 20.0, 1000),                                                                       // 创业板涨停
		q("sh688001", "华兴源创", 12.00, 10.00, 20.0, 1000),                                                                      // 科创涨停
		q("bj920000", "安徽凤凰", 13.00, 10.00, 30.0, 1000),                                                                      // 北交所涨停
		q("sh600001", "ST测试", 10.50, 10.00, 5.0, 1000),                                                                       // ST涨停
		q("sz000001", "平安银行", 9.00, 10.00, -10.0, 1000),                                                                      // 跌停
		q("sz300002", "神州泰岳", 8.00, 10.00, -8.5, 1000),                                                                       // <-7
		q("sz000002", "万科A", 9.50, 10.00, -5.0, 1000),                                                                        // -7~-5 边界 -5
		q("sz000003", "万科B", 9.70, 10.00, -3.0, 1000),                                                                        // -5~-3
		q("sz000004", "国华", 9.90, 10.00, -1.5, 1000),                                                                         // -3~-1
		q("sz000005", "世纪星源", 9.99, 10.00, -0.5, 1000),                                                                       // -1~0
		q("sz000006", "深振业", 10.00, 10.00, 0, 1000),                                                                          // 平
		q("sz000007", "全新好", 10.05, 10.00, 0.5, 1000),                                                                        // 0~1
		q("sz000008", "神州高铁", 10.25, 10.00, 2.5, 1000),                                                                       // 1~3
		q("sz000009", "中国宝安", 10.40, 10.00, 4.0, 1000),                                                                       // 3~5
		q("sz000010", "美丽生态", 10.60, 10.00, 6.0, 1000),                                                                       // 5~7
		q("sz000011", "深物业", 10.80, 10.00, 8.0, 1000),                                                                        // >7
		{Sym: data.Symbol{Market: data.MarketSZ, Code: "000012"}, Trade: 0, Prev: 10, Pct: 0, Volume: 0, Board: BoardSZMain}, // 停牌
	}
	b := AggregateBreadth(rows)
	if b.LimitUp != 5 {
		t.Fatalf("涨停=%d want 5", b.LimitUp)
	}
	if b.LimitDown != 1 {
		t.Fatalf("跌停=%d want 1", b.LimitDown)
	}
	if b.Suspended != 1 {
		t.Fatalf("停牌=%d want 1", b.Suspended)
	}
	if b.Flat != 1 {
		t.Fatalf("平盘=%d want 1", b.Flat)
	}
	if b.Total != 17 {
		t.Fatalf("total=%d want 17", b.Total)
	}
	if b.Up+b.Down+b.Flat != b.Total {
		t.Fatalf("涨跌平之和 %d != total %d", b.Up+b.Down+b.Flat, b.Total)
	}
}

func Test分布边界恰好百分比(t *testing.T) {
	rows := []quoteLite{
		q("sz000020", "深华发", 10.01, 10, 1.0, 1),
		q("sz000021", "深科技", 10.03, 10, 3.0, 1),
		q("sz000022", "深赤湾", 10.05, 10, 5.0, 1),
		q("sz000023", "深天地", 10.07, 10, 7.0, 1),
	}
	b := AggregateBreadth(rows)
	if b.Histogram[7] != 1 || b.Histogram[8] != 1 || b.Histogram[9] != 1 || b.Histogram[10] != 1 {
		t.Fatalf("边界档计数异常: %+v", b.Histogram)
	}
}
