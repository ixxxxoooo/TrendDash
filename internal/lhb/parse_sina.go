package lhb

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

var (
	reSinaReason  = regexp.MustCompile(`(?s)<span style="font-weight:bold;font-size:14px;">\s*([^<]+?)\s*</span>`)
	reShowDetail  = regexp.MustCompile(`showDetail\('([^']+)','([^']+)','([^']+)'`)
	reSinaListRow = regexp.MustCompile(`(?s)<tr class="head">\s*<td[^>]*>\s*\d+\s*</td>(.*?)</tr>`)
)

// parseSinaDayHTML 解析新浪龙虎榜每日详情页 HTML(已解码为 UTF-8)。
func parseSinaDayHTML(html, date string) ([]Entry, error) {
	if !strings.Contains(html, "showDetail(") {
		return nil, &data.InvalidDataError{Reason: "新浪龙虎榜页面结构缺失"}
	}
	// 按 reason 分段
	type segment struct {
		reason string
		body   string
	}
	var segs []segment
	parts := reSinaReason.Split(html, -1)
	reasons := reSinaReason.FindAllStringSubmatch(html, -1)
	if len(reasons) == 0 {
		return nil, &data.InvalidDataError{Reason: "新浪龙虎榜无上榜原因块"}
	}
	for i, rm := range reasons {
		body := ""
		if i+1 < len(parts) {
			body = parts[i+1]
		}
		segs = append(segs, segment{reason: strings.TrimSpace(rm[1]), body: body})
	}
	var entries []Entry
	for _, seg := range segs {
		if seg.reason == "" {
			continue
		}
		for _, row := range reSinaListRow.FindAllStringSubmatch(seg.body, -1) {
			inner := row[1]
			if strings.Contains(inner, "股票代码") || !strings.Contains(inner, "showDetail(") {
				continue
			}
			md := reShowDetail.FindStringSubmatch(inner)
			if len(md) < 4 {
				continue
			}
			listKind, code, rowDate := md[1], md[2], md[3]
			if date != "" && rowDate != date {
				continue
			}
			cells := extractTDTexts(inner)
			if len(cells) < 6 {
				continue
			}
			// 行内 td 顺序:代码 名称 收盘价 对应值 成交量 成交额 [详情]
			name := stripHTMLTags(cells[1])
			e := Entry{
				Date:     rowDate,
				Code:     normalizeCode(code),
				Name:     name,
				Full:     codeToFull(code),
				Reason:   seg.reason,
				ListKind: listKind,
			}
			if v, ok := parseFloat(stripHTMLTags(cells[2])); ok {
				e.Close = v
			}
			if v, ok := parseFloat(stripHTMLTags(cells[3])); ok {
				e.ChangePct = v
			}
			if v, ok := parseWan(stripHTMLTags(cells[5])); ok {
				e.TurnoverAmount = v
			}
			entries = append(entries, e)
		}
	}
	if len(entries) == 0 {
		return nil, &data.InvalidDataError{Reason: "新浪龙虎榜无上榜个股"}
	}
	return entries, nil
}

func extractTDTexts(rowInner string) []string {
	re := regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
	var out []string
	for _, m := range re.FindAllStringSubmatch(rowInner, -1) {
		out = append(out, m[1])
	}
	return out
}

// parseSinaSeatJSONP 解析 InvestConsultService.getLHBComBSData JSONP 响应。
func parseSinaSeatJSONP(body []byte) (buyers, sellers []Seat, err error) {
	text := decodePage(body)
	i := strings.Index(text, "(")
	j := strings.LastIndex(text, ")")
	if i < 0 || j <= i {
		return nil, nil, &data.InvalidDataError{Reason: "新浪席位 JSONP 格式"}
	}
	payload := text[i+1 : j]
	var root struct {
		Buy  []sinaSeatRec `json:"buy"`
		Sell []sinaSeatRec `json:"sell"`
	}
	if err := json.Unmarshal([]byte(payload), &root); err != nil {
		return nil, nil, &data.InvalidDataError{Reason: "新浪席位 JSON"}
	}
	buyers = sinaSeats(root.Buy)
	sellers = sinaSeats(root.Sell)
	return buyers, sellers, nil
}

type sinaSeatRec struct {
	ComName    string  `json:"comName"`
	BuyAmount  string  `json:"buyAmount"`
	SellAmount string  `json:"sellAmount"`
	NetAmount  float64 `json:"netAmount"`
}

func sinaSeats(recs []sinaSeatRec) []Seat {
	var out []Seat
	for _, r := range recs {
		name := strings.TrimSpace(r.ComName)
		buy, _ := parseWan(r.BuyAmount)
		sell, _ := parseWan(r.SellAmount)
		inst, hot := seatFlags(name)
		out = append(out, Seat{Name: name, Buy: buy, Sell: sell, Institution: inst, Hot: hot})
	}
	return out
}

func sumSeatBuy(seats []Seat) float64 {
	var n float64
	for _, s := range seats {
		n += s.Buy
	}
	return n
}

func sumSeatSell(seats []Seat) float64 {
	var n float64
	for _, s := range seats {
		n += s.Sell
	}
	return n
}
