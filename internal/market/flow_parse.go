package market

import (
	"sort"
	"strings"
)

type mfTrendRow struct {
	OpenDate    string    `json:"opendate"`
	Turnover    flexFloat `json:"turnover"`
	NetAmount   flexFloat `json:"netamount"`
	R0Net       flexFloat `json:"r0_net"`
	ChangeRatio flexFloat `json:"changeratio"`
}

type mfDistRow struct {
	OpenDate  string    `json:"opendate"`
	Turnover  flexFloat `json:"turnover"`
	NetAmount flexFloat `json:"netamount"`
	R0Net     flexFloat `json:"r0_net"`
	R1Net     flexFloat `json:"r1_net"`
	R2Net     flexFloat `json:"r2_net"`
	R3Net     flexFloat `json:"r3_net"`
}

type mfSectorRow struct {
	Name           flexName  `json:"name"`
	AvgChangeRatio flexFloat `json:"avg_changeratio"`
	NetAmount      flexFloat `json:"netamount"`
}

type mfStockRankRow struct {
	Symbol      string    `json:"symbol"`
	Name        flexName  `json:"name"`
	ChangeRatio flexFloat `json:"changeratio"`
	NetAmount   flexFloat `json:"netamount"`
	R0Net       flexFloat `json:"r0_net"`
	R1Net       flexFloat `json:"r1_net"`
}

func tiersFromDist(r mfDistRow) FlowTiers {
	return FlowTiers{
		ExtraLarge: yuanToYi(float64(r.R0Net)),
		Large:      yuanToYi(float64(r.R1Net)),
		Medium:     yuanToYi(float64(r.R2Net)),
		Small:      yuanToYi(float64(r.R3Net)),
	}
}

func mainPct(turnoverYi float64, mainYi float64) float64 {
	if turnoverYi <= 0 {
		return 0
	}
	return abs(mainYi) / turnoverYi * 100
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func parseDateRowsDist(rows []mfDistRow) []mfDistRow {
	sort.Slice(rows, func(i, j int) bool {
		return strings.Compare(rows[i].OpenDate, rows[j].OpenDate) < 0
	})
	return rows
}

func seriesMain(rows []mfDistRow, n int) []float64 {
	rows = parseDateRowsDist(rows)
	if len(rows) == 0 {
		return nil
	}
	if n > len(rows) {
		n = len(rows)
	}
	out := make([]float64, n)
	start := len(rows) - n
	for i := 0; i < n; i++ {
		r := rows[start+i]
		out[i] = yuanToYi(float64(r.R0Net) + float64(r.R1Net))
	}
	return out
}

func mfErrorBody(raw []byte) bool {
	return strings.Contains(string(raw), "__ERROR")
}
