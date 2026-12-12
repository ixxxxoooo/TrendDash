package market

import (
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

type fakeDaily struct {
	bars map[string][]data.KLineBar
}

func (f *fakeDaily) DailyBars(sym data.Symbol) ([]data.KLineBar, bool) {
	b, ok := f.bars[sym.Full()]
	return b, ok
}

func amtBar(date string, yi float64) data.KLineBar {
	return data.KLineBar{Date: date, Amount: yi * 1e8}
}

func TestClassifyTurnover(t *testing.T) {
	if classifyTurnover(6, 9) != TurnoverExpand {
		t.Fatal("应放量")
	}
	if classifyTurnover(-6, -9) != TurnoverShrink {
		t.Fatal("应缩量")
	}
	if classifyTurnover(3, 3) != TurnoverFlat {
		t.Fatal("应平量")
	}
}

func TestComputeTurnoverAmount(t *testing.T) {
	r := &fakeDaily{bars: map[string][]data.KLineBar{
		"sh000001": {
			amtBar("2025-12-08", 8000),
			amtBar("2025-12-09", 8200),
			amtBar("2025-12-10", 8100),
			amtBar("2025-12-11", 7900),
			amtBar("2025-12-12", 7950),
			amtBar("2025-12-13", 7000), // 今日 K 线部分值,应用 TodayYi
		},
		"sz399001": {
			amtBar("2025-12-08", 7000),
			amtBar("2025-12-09", 7100),
			amtBar("2025-12-10", 7050),
			amtBar("2025-12-11", 7000),
			amtBar("2025-12-12", 7020),
			amtBar("2025-12-13", 6000),
		},
	}}
	p := TurnoverParams{
		TodayYi:   17284, // 较 12-12 全天 15950 大幅放量
		Intraday:  true,
		TodayDate: "2025-12-13",
		IncludeBJ: false,
	}
	ins := computeTurnover(r, p)
	if !ins.HasCompare {
		t.Fatal("应有对比数据")
	}
	if ins.Tag != TurnoverExpand {
		t.Fatalf("应放量, got %v vsPrev=%.1f vsAvg=%.1f", ins.Tag, ins.VsPrevPct, ins.VsAvg5Pct)
	}
	if len(ins.Bars5) != 6 {
		t.Fatalf("应有 5+今日 共 6 柱, got %d", len(ins.Bars5))
	}
}

func TestComputeTurnoverNoHistory(t *testing.T) {
	ins := computeTurnover(&fakeDaily{bars: map[string][]data.KLineBar{}}, TurnoverParams{TodayYi: 100})
	if ins.HasCompare {
		t.Fatal("无历史不应对比")
	}
}

func TestMergeIndexScopeBJ(t *testing.T) {
	r := &fakeDaily{bars: map[string][]data.KLineBar{
		"sh000001": {amtBar("2025-12-12", 100)},
		"sz399001": {amtBar("2025-12-12", 100)},
		"bj899050": {amtBar("2025-12-12", 10)},
	}}
	_, _, scope := mergeIndexDaily(r, true)
	if scope != "沪 + 深 + 北" {
		t.Fatalf("scope=%q", scope)
	}
}

func volBar(date string, vol float64) data.KLineBar { return data.KLineBar{Date: date, Volume: vol} }

// 指数日 K 只有成交量:用今日成交额折算历史,界面仍显示成交额,放量 / 缩量按成交量之比判断。
func TestComputeTurnoverVolumeFallback(t *testing.T) {
	r := &fakeDaily{bars: map[string][]data.KLineBar{
		"sh000001": {
			volBar("2025-12-08", 400), volBar("2025-12-09", 410), volBar("2025-12-10", 405),
			volBar("2025-12-11", 395), volBar("2025-12-12", 400), volBar("2025-12-13", 520),
		},
		"sz399001": {
			volBar("2025-12-08", 600), volBar("2025-12-09", 610), volBar("2025-12-10", 605),
			volBar("2025-12-11", 595), volBar("2025-12-12", 600), volBar("2025-12-13", 780),
		},
	}}
	// 休市日 / 盘后:TodayDate 是自然日,日 K 最后一根日期不同,也要以最后一根为「当前」。
	ins := computeTurnover(r, TurnoverParams{TodayYi: 13000, TodayDate: "2025-12-14"})
	if !ins.HasCompare || ins.UseVolume || !ins.Estimated {
		t.Fatalf("应折算为成交额并有对比: %+v", ins)
	}
	if ins.Tag != TurnoverExpand {
		t.Fatalf("成交量涨 30%% 应放量, got %v (%.1f%%)", ins.Tag, ins.VsPrevPct)
	}
	if ins.Today != 13000 || len(ins.Bars5) != 6 {
		t.Fatalf("今日应为 13000 亿且有 6 柱: %+v", ins)
	}
	if got := ins.Bars5[len(ins.Bars5)-1].Value; got != 13000 {
		t.Fatalf("今日柱应等于今日成交额, got %v", got)
	}
	// 昨日折算成交额 = 13000 / 1.3 = 10000 亿;较昨日差额 3000 亿。
	if d := ins.VsPrevYi; d < 2990 || d > 3010 {
		t.Fatalf("较昨日差额应约 3000 亿, got %v", d)
	}
}
