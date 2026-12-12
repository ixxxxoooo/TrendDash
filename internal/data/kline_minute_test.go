package data

import (
	"context"
	"errors"
	"testing"
)

func TestMinutePeriods(t *testing.T) {
	for p, want := range map[KLinePeriod]int{PeriodM5: 5, PeriodM15: 15, PeriodM30: 30, PeriodM60: 60, PeriodDay: 0, PeriodMonth: 0} {
		if p.MinuteScale() != want || p.IsMinute() != (want > 0) {
			t.Errorf("%s: MinuteScale=%d 期望 %d", p, p.MinuteScale(), want)
		}
	}
	if PeriodM15.Title() != "15分" || PeriodDay.Title() != "日K" {
		t.Error("周期标题不对")
	}
	if SupportsMinuteKLine(Symbol{Market: MarketSH, Code: "600519"}) != true {
		t.Error("A 股应支持分钟 K")
	}
}

func TestParseSinaMinuteKLine(t *testing.T) {
	raw := `[{"day":"2026-12-11 14:50:00","open":"10.0","high":"10.2","low":"9.9","close":"10.1","volume":"123400"},
	{"day":"2026-12-11 14:55:00","open":"10.1","high":"10.3","low":"10.0","close":"10.2","volume":"50000"}]`
	se, err := parseSinaKLine([]byte(raw), Symbol{Market: MarketSH, Code: "600519"}, PeriodM5, sinaLayoutAShare, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(se.Bars) != 2 || se.Bars[0].Date != "2026-12-11 14:50" {
		t.Fatalf("分钟 K 应保留到分钟: %+v", se.Bars)
	}
	if se.Bars[0].Volume != 1234 {
		t.Errorf("成交量应换算为手: %v", se.Bars[0].Volume)
	}
	if se.Adjust != AdjustNone {
		t.Errorf("新浪不提供复权: %q", se.Adjust)
	}
}

func TestParseTencentKLineAdjust(t *testing.T) {
	sym := Symbol{Market: MarketSH, Code: "600519"}
	mk := func(key string) []byte {
		return []byte(`{"data":{"sh600519":{"` + key + `":[["2026-12-11","10","10.5","10.8","9.9","1000"]]}}}`)
	}
	se, err := parseTencentKLine(mk("qfqday"), sym, PeriodDay)
	if err != nil || se.Adjust != AdjustQFQ {
		t.Fatalf("qfqday 应识别为前复权: %v %q", err, se.Adjust)
	}
	se, err = parseTencentKLine(mk("day"), sym, PeriodDay)
	if err != nil || se.Adjust != AdjustNone {
		t.Fatalf("day 应识别为不复权: %v %q", err, se.Adjust)
	}
}

func TestAdjustContext(t *testing.T) {
	if KLineAdjustFrom(context.Background()) != AdjustQFQ {
		t.Error("默认应为前复权")
	}
	if KLineAdjustFrom(WithKLineAdjust(context.Background(), AdjustNone)) != AdjustNone {
		t.Error("ctx 应携带不复权")
	}
}

func TestMinuteUnsupportedProviders(t *testing.T) {
	ctx := context.Background()
	sym := Symbol{Market: MarketSH, Code: "600519"}
	if _, err := (&TencentProvider{}).FetchKLine(ctx, sym, PeriodM5); !errors.Is(err, ErrUnsupported) {
		t.Errorf("腾讯不支持分钟 K: %v", err)
	}
	if _, err := (&YahooProvider{}).FetchKLine(ctx, sym, PeriodM5); !errors.Is(err, ErrUnsupported) {
		t.Errorf("雅虎不支持分钟 K: %v", err)
	}
	if _, err := (&TradingViewProvider{}).FetchKLine(ctx, sym, PeriodM5); !errors.Is(err, ErrUnsupported) {
		t.Errorf("TradingView 不支持分钟 K: %v", err)
	}
}

func TestDemoMinuteKLine(t *testing.T) {
	r := NewDemoRouter()
	got, err := r.KLine(WithKLineAdjust(context.Background(), AdjustNone), Symbol{Market: MarketSH, Code: "600519"}, PeriodM15)
	if err != nil || len(got.Value.Bars) == 0 {
		t.Fatalf("演示分钟 K 失败: %v", err)
	}
	if d := got.Value.Bars[0].Date; len(d) != 16 {
		t.Errorf("演示分钟 K 日期应带时间: %q", d)
	}
	if got.Value.Adjust != AdjustNone {
		t.Errorf("演示源应回写请求的复权方式: %q", got.Value.Adjust)
	}
}
