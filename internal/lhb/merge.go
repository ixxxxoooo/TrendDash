package lhb

import "strings"

// enrichSinaWithJqka 用同花顺列表净买/成交额补强新浪条目(按代码+原因或代码)。
func enrichSinaWithJqka(entries []Entry, enrich map[string]jqkaEnrich) []Entry {
	if len(enrich) == 0 {
		return entries
	}
	out := make([]Entry, len(entries))
	copy(out, entries)
	for i := range out {
		e := &out[i]
		if e.NetBuy != 0 && e.TurnoverAmount != 0 {
			continue
		}
		if je, ok := enrich[e.Code+"#"+e.Reason]; ok {
			applyJqkaEnrich(e, je)
			continue
		}
		if je, ok := enrich[e.Code]; ok {
			if e.NetBuy == 0 {
				e.NetBuy = je.NetBuy
			}
			if e.TurnoverAmount == 0 {
				e.TurnoverAmount = je.Turnover
			}
		}
	}
	return out
}

func applyJqkaEnrich(e *Entry, je jqkaEnrich) {
	if e.NetBuy == 0 && je.NetBuy != 0 {
		e.NetBuy = je.NetBuy
	}
	if e.TurnoverAmount == 0 && je.Turnover != 0 {
		e.TurnoverAmount = je.Turnover
	}
	if je.BuyYi > 0 && e.BuyAmt == 0 {
		e.BuyAmt = je.BuyYi * 10000
	}
	if je.SellYi > 0 && e.SellAmt == 0 {
		e.SellAmt = je.SellYi * 10000
	}
}

// mergeReason 合并重复原因(分号分隔,去重)。
func mergeReason(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	if strings.Contains(a, b) {
		return a
	}
	return a + ";" + b
}
