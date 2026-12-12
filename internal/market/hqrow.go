package market

import (
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// hqRow 新浪全市场榜单一行(解析用)。
type hqRow struct {
	Symbol        string    `json:"symbol"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Trade         string    `json:"trade"`
	Settlement    string    `json:"settlement"`
	High          string    `json:"high"`
	Low           string    `json:"low"`
	ChangePercent flexFloat `json:"changepercent"`
	Volume        flexFloat `json:"volume"`
	Amount        flexFloat `json:"amount"`
	TurnoverRatio flexFloat `json:"turnoverratio"`
}

func (r hqRow) symbol() (data.Symbol, bool) {
	if r.Symbol != "" {
		return data.ParseSymbol(r.Symbol)
	}
	if r.Code != "" {
		// code 无市场前缀时无法唯一解析
		return data.Symbol{}, false
	}
	return data.Symbol{}, false
}

func parseHQRows(raw []hqRow) []quoteLite {
	out := make([]quoteLite, 0, len(raw))
	for _, r := range raw {
		sym, ok := r.symbol()
		if !ok {
			continue
		}
		out = append(out, quoteLite{
			Sym:         sym,
			Name:        r.Name,
			Trade:       atof(r.Trade),
			Prev:        atof(r.Settlement),
			High:        atof(r.High),
			Low:         atof(r.Low),
			Pct:         float64(r.ChangePercent),
			Volume:      int64(r.Volume),
			AmountY:     float64(r.Amount),
			TurnoverPct: float64(r.TurnoverRatio),
			Board:       classifyBoard(sym),
		})
	}
	return out
}

// quoteLite 广度统计用精简行情。
type quoteLite struct {
	Sym         data.Symbol
	Name        string
	Trade       float64
	Prev        float64
	High        float64
	Low         float64
	Pct         float64
	Volume      int64
	AmountY     float64 // 元
	TurnoverPct float64 // 换手率 (%)
	Board       BoardKind
}
