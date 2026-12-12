package gui

import (
	"fmt"
	"math"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/market"
)

// fmtYi 亿元数值文案;≥1 万亿用「万亿」,否则「亿」(与 prototype pages_market.js 一致)。
func fmtYi(v float64, signed bool) string {
	a := math.Abs(v)
	var t string
	switch {
	case a >= 10000:
		t = fmt.Sprintf("%.2f万亿", a/10000)
	case a >= 100:
		t = fmt.Sprintf("%.0f亿", a)
	default:
		t = fmt.Sprintf("%.2f亿", a)
	}
	if signed {
		if v >= 0 {
			return "+" + t
		}
		return "-" + t
	}
	if v < 0 {
		return "-" + t
	}
	return t
}

// fmtBoardTime 看板数据时间标注。
func fmtBoardTime(t time.Time) string {
	if t.IsZero() {
		return "--"
	}
	return t.In(chinatime.Zone).Format("15:04:05")
}

// boardModOrder 看板模块展示顺序(与 prototype 一致)。
var boardModOrder = []string{"aidx", "sentiment", "flow", "rank", "global", "commodity"}

var boardModTitles = map[string]string{
	"aidx":      "A 股主要指数",
	"sentiment": "市场情绪",
	"flow":      "资金流向 · 全市场",
	"rank":      "个股主力资金榜",
	"global":    "海外与港股",
	"commodity": "大宗商品与 A50",
}

func boardModOn(mods []string, id string) bool {
	for _, x := range mods {
		if x == id {
			return true
		}
	}
	return false
}

// sumBoardAmount 两市成交额(各板块金额合计,亿元)。
func sumBoardAmount(b market.Breadth) float64 {
	var s float64
	for _, bs := range b.Boards {
		s += bs.Amount
	}
	return s
}

// fillCols 按个数计算列数,铺满每一行(与 prototype pages_market.js 一致)。
func fillCols(n int) int {
	if n <= 0 {
		return 1
	}
	best, bc := 4, 1_000_000_000
	for _, c := range []int{6, 5, 4, 3} {
		if c > n {
			continue
		}
		rows := (n + c - 1) / c
		blank := rows*c - n
		cost := blank*2 + rows
		if cost < bc {
			bc = cost
			best = c
		}
	}
	if best > n {
		return n
	}
	return best
}
