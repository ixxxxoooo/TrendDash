package lhb

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

var (
	reJqkaListRow   = regexp.MustCompile(`(?s)<tr[^>]*>\s*<td[^>]*>.*?</td>\s*<td[^>]*>(\d{6})</td>\s*<td[^>]*>.*?class="stock"[^>]*>([^<]+)</a></td>\s*<td[^>]*>([^<]+)</td>\s*<td[^>]*>([^<]+)</td>\s*<td[^>]*>([^<]+)</td>\s*<td[^>]*>([^<]+)</td>`)
	reJqkaStockCont = regexp.MustCompile(`(?s)<div class="stockcont" stockcode="(\d{6})" rid='([^']+)'[^>]*>.*?<p>([^<]+)</p>.*?成交额：([^&]+)&nbsp;.*?合计买入：<span[^>]*>([^<]+)</span>亿元&nbsp;.*?合计卖出：<span[^>]*>([^<]+)</span>亿元&nbsp;.*?净额：<span[^>]*>([^<]+)</span>亿元`)
	reJqkaSeatBlock = regexp.MustCompile(`(?s)买入金额最大的前5名营业部.*?<tbody>(.*?)</tbody>`)
	reJqkaSellBlock = regexp.MustCompile(`(?s)卖出金额最大的前5名营业部.*?<tbody>(.*?)</tbody>`)
	reJqkaSeatRow   = regexp.MustCompile(`(?s)<tr>\s*<td[^>]*>.*?title="([^"]*)"[^>]*>.*?</td>\s*<td[^>]*>([^<]+)</td>\s*<td[^>]*>([^<]+)</td>\s*<td[^>]*>([^<]+)</td>`)
)

type jqkaEnrich struct {
	NetBuy, Turnover, BuyYi, SellYi float64
	Reason                          string
	RID                             string
}

// parseJqkaReportHTML 解析同花顺日报页:列表行 + 嵌入的 seat 块(用于补强或备用整页)。
func parseJqkaReportHTML(html, date string) ([]Entry, map[string]jqkaEnrich, error) {
	if !strings.Contains(html, "market-lh") && !strings.Contains(html, "净买入额") {
		return nil, nil, &data.InvalidDataError{Reason: "同花顺龙虎榜页面结构缺失"}
	}
	enrich := make(map[string]jqkaEnrich)
	var entries []Entry
	seen := make(map[string]struct{})
	for _, m := range reJqkaListRow.FindAllStringSubmatch(html, -1) {
		code, name := m[1], strings.TrimSpace(m[2])
		closeStr, chgStr, amtStr, netStr := m[3], m[4], m[5], m[6]
		e := Entry{
			Date: date,
			Code: code,
			Name: name,
			Full: codeToFull(code),
		}
		if v, ok := parseFloat(closeStr); ok {
			e.Close = v
		}
		if v, ok := parseFloat(strings.TrimSuffix(chgStr, "%")); ok {
			e.ChangePct = v
		}
		if v, ok := parseWan(amtStr); ok {
			e.TurnoverAmount = v
		}
		if v, ok := parseWan(netStr); ok {
			e.NetBuy = v
		}
		key := code + "|" + name
		if _, ok := seen[key]; ok {
			// 同日同代码多条:保留首条列表价,净买在 seat 块里按 rid 区分
			continue
		}
		seen[key] = struct{}{}
		entries = append(entries, e)
		enrich[code] = jqkaEnrich{NetBuy: e.NetBuy, Turnover: e.TurnoverAmount}
	}
	// 明细块:按 stockcont 更新 reason / 精确净买
	for _, m := range reJqkaStockCont.FindAllStringSubmatch(html, -1) {
		code, rid, title := m[1], m[2], strings.TrimSpace(m[3])
		reason := jqkaTitleReason(title)
		buyYi, _ := parseFloat(m[5])
		sellYi, _ := parseFloat(m[6])
		netYi, _ := parseFloat(m[7])
		block := m[0]
		je := jqkaEnrich{
			RID:    rid,
			Reason: reason,
			BuyYi:  buyYi,
			SellYi: sellYi,
			NetBuy: netYi * 10000,
		}
		if v, ok := parseWan(m[4]); ok {
			je.Turnover = v
		}
		enrich[rid] = je
		enrich[code+"#"+reason] = je
		_ = block
	}
	return entries, enrich, nil
}

func jqkaTitleReason(title string) string {
	// 金风科技(002202)明细：日涨幅偏离值达7%的证券
	if i := strings.Index(title, "明细："); i >= 0 {
		return strings.TrimSpace(title[i+len("明细："):])
	}
	if i := strings.Index(title, "明细:"); i >= 0 {
		return strings.TrimSpace(title[i+len("明细:"):])
	}
	return strings.TrimSpace(title)
}

// parseJqkaSeatsFromStockCont 在同花顺日报 HTML 中按 rid 提取席位。
func parseJqkaSeatsFromStockCont(html, rid string) (buyers, sellers []Seat, buyAmt, sellAmt, netBuy float64, ok bool) {
	pat := regexp.MustCompile(`(?s)<div class="stockcont"[^>]*rid='` + regexp.QuoteMeta(rid) + `'[^>]*>(.*?)</div>\s*</div>\s*</div>`)
	m := pat.FindStringSubmatch(html)
	if len(m) < 2 {
		return nil, nil, 0, 0, 0, false
	}
	block := m[1]
	if bm := reJqkaSeatBlock.FindStringSubmatch(block); len(bm) > 1 {
		buyers = parseJqkaSeatRows(bm[1])
	}
	if sm := reJqkaSellBlock.FindStringSubmatch(block); len(sm) > 1 {
		sellers = parseJqkaSeatRows(sm[1])
	}
	buyAmt, sellAmt = sumSeatBuy(buyers), sumSeatSell(sellers)
	if buyAmt > 0 || sellAmt > 0 {
		netBuy = buyAmt - sellAmt
	}
	return buyers, sellers, buyAmt, sellAmt, netBuy, len(buyers)+len(sellers) > 0
}

func parseJqkaSeatRows(tbody string) []Seat {
	var out []Seat
	for _, m := range reJqkaSeatRow.FindAllStringSubmatch(tbody, -1) {
		name := strings.TrimSpace(m[1])
		buy, _ := parseWan(m[2])
		sell, _ := parseWan(m[3])
		inst, hot := seatFlags(name)
		out = append(out, Seat{Name: name, Buy: buy, Sell: sell, Institution: inst, Hot: hot})
	}
	return out
}

func jqkaReportURL(date string) string {
	d := strings.ReplaceAll(date, "-", "")
	return fmt.Sprintf("https://data.10jqka.com.cn/ifmarket/lhbggxq/report/%s/", d)
}
