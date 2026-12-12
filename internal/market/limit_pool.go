package market

import (
	"math"
	"sort"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// LimitPoolRow 涨跌停榜单行。
type LimitPoolRow struct {
	Full        string // 带市场前缀,与 data.Symbol.Full 一致
	Name        string
	Price       float64
	ChangePct   float64
	Amplitude   float64 // 振幅 (%)
	HighPct     float64 // 相对昨收的最高涨幅 (%),炸板列表展示
	AmountYi    float64 // 成交额,亿元
	TurnoverPct float64 // 换手率 (%)
}

// LimitPoolStats 涨跌停汇总(不含连板时 MaxConsecutive 为 0)。
type LimitPoolStats struct {
	LimitUp        int
	LimitDown      int
	Blast          int
	SealRate       float64 // 封板率 0–100;无涨停与炸板时为 0
	MaxConsecutive int     // 最高连板,0 表示无数据不展示
}

// LimitPools 涨停 / 跌停 / 炸板池。
type LimitPools struct {
	Up, Down, Blast []LimitPoolRow
	Stats           LimitPoolStats
	UpdatedAt       time.Time
}

func isLimitBlast(sym data.Symbol, name string, prev, trade, high, pct float64, vol int64) bool {
	if isSuspended(trade, vol, pct) || prev <= 0 || high <= 0 {
		return false
	}
	if isLimitUp(sym, name, prev, trade, pct) {
		return false
	}
	r := limitRatio(sym, name)
	up, _ := limitPrices(prev, r)
	return nearPrice(high, up)
}

func quoteAmplitude(prev, high, low float64) float64 {
	if prev <= 0 || high <= 0 || low <= 0 {
		return 0
	}
	return (high - low) / prev * 100
}

func quoteHighPct(prev, high float64) float64 {
	if prev <= 0 || high <= 0 {
		return 0
	}
	return (high/prev - 1) * 100
}

func rowFromQuote(q quoteLite) LimitPoolRow {
	return LimitPoolRow{
		Full:        q.Sym.Full(),
		Name:        q.Name,
		Price:       q.Trade,
		ChangePct:   q.Pct,
		Amplitude:   quoteAmplitude(q.Prev, q.High, q.Low),
		HighPct:     quoteHighPct(q.Prev, q.High),
		AmountYi:    yuanToYi(q.AmountY),
		TurnoverPct: q.TurnoverPct,
	}
}

// BuildLimitPools 由全市场行情行划分涨停 / 跌停 / 炸板池(纯函数,便于单测)。
func BuildLimitPools(rows []quoteLite, updatedAt time.Time) LimitPools {
	var out LimitPools
	out.UpdatedAt = updatedAt
	for _, q := range rows {
		if isSuspended(q.Trade, q.Volume, q.Pct) {
			continue
		}
		switch {
		case isLimitUp(q.Sym, q.Name, q.Prev, q.Trade, q.Pct):
			out.Up = append(out.Up, rowFromQuote(q))
		case isLimitDown(q.Sym, q.Name, q.Prev, q.Trade, q.Pct):
			out.Down = append(out.Down, rowFromQuote(q))
		case isLimitBlast(q.Sym, q.Name, q.Prev, q.Trade, q.High, q.Pct, q.Volume):
			out.Blast = append(out.Blast, rowFromQuote(q))
		}
	}
	cmp := func(a, b LimitPoolRow) bool {
		if math.Abs(a.AmountYi-b.AmountYi) > 1e-9 {
			return a.AmountYi > b.AmountYi
		}
		return a.Full < b.Full
	}
	sort.Slice(out.Up, func(i, j int) bool { return cmp(out.Up[i], out.Up[j]) })
	sort.Slice(out.Down, func(i, j int) bool { return cmp(out.Down[i], out.Down[j]) })
	sort.Slice(out.Blast, func(i, j int) bool { return cmp(out.Blast[i], out.Blast[j]) })

	out.Stats.LimitUp = len(out.Up)
	out.Stats.LimitDown = len(out.Down)
	out.Stats.Blast = len(out.Blast)
	den := out.Stats.LimitUp + out.Stats.Blast
	if den > 0 {
		out.Stats.SealRate = float64(out.Stats.LimitUp) / float64(den) * 100
	}
	return out
}
