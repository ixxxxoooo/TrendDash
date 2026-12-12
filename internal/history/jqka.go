package history

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

var jqkaReferer = map[string]string{"Referer": "https://stockpage.10jqka.com.cn/"}

// jqkaLineID 同花顺 URL 中的标的段,如 hs_600519、hs_1A0001。
func jqkaLineID(sym data.Symbol) string {
	code := sym.Code
	if sym.Market == data.MarketSH && sym.Kind() == data.KindIndex && code == "000001" {
		return "hs_1A0001"
	}
	return "hs_" + code
}

func jqkaURL(sym data.Symbol, adjustCode string) string {
	return fmt.Sprintf("https://d.10jqka.com.cn/v6/line/%s/%s/all.js", jqkaLineID(sym), adjustCode)
}

type jqkaPayload struct {
	Start       string
	Total       int
	SortYear    [][]int
	PriceFactor int
	Price       string
	Volumn      string
	Dates       string
}

func parseJQKAJSONP(body []byte) (jqkaPayload, error) {
	text := string(body)
	l := strings.IndexByte(text, '{')
	if l < 0 {
		return jqkaPayload{}, &data.InvalidDataError{Reason: "同花顺 JSONP"}
	}
	r := strings.LastIndex(text, ");")
	if r <= l {
		r = strings.LastIndex(text, "}") + 1
	}
	raw := []byte(text[l:r])
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return jqkaPayload{}, &data.InvalidDataError{Reason: "同花顺 JSON"}
	}
	p := jqkaPayload{
		Start:       asString(m["start"]),
		Total:       int(asNumber(m["total"])),
		Price:       asString(m["price"]),
		Volumn:      asString(m["volumn"]),
		Dates:       asString(m["dates"]),
		PriceFactor: int(asNumber(m["priceFactor"])),
	}
	if sy, ok := m["sortYear"].([]any); ok {
		for _, row := range sy {
			arr, _ := row.([]any)
			if len(arr) < 2 {
				continue
			}
			p.SortYear = append(p.SortYear, []int{int(asNumber(arr[0])), int(asNumber(arr[1]))})
		}
	}
	return p, nil
}

func asString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func asNumber(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	case json.Number:
		f, _ := x.Float64()
		return f
	default:
		return 0
	}
}

// decodeJQKA 解析同花顺全量日线(不复权 OHLC);成交额恒为 0。
func decodeJQKA(p jqkaPayload) (*dayStore, error) {
	fac := p.PriceFactor
	if fac <= 0 {
		fac = 100
	}
	scale := float64(fac)
	dates := strings.Split(p.Dates, ",")
	prices := strings.Split(p.Price, ",")
	vols := strings.Split(p.Volumn, ",")
	if len(dates) == 0 || len(prices)/4 != len(dates) || len(vols) != len(dates) {
		return nil, &data.InvalidDataError{Reason: "同花顺字段长度"}
	}
	store := &dayStore{Source: ProviderJQKA}
	for yi := 0; yi < len(p.SortYear) && len(store.Dates) < len(dates); yi++ {
		if len(p.SortYear[yi]) < 2 {
			continue
		}
		year, cnt := p.SortYear[yi][0], p.SortYear[yi][1]
		for j := 0; j < cnt && len(store.Dates) < len(dates); j++ {
			idx := len(store.Dates)
			mmdd := dates[idx]
			if len(mmdd) != 4 {
				return nil, &data.InvalidDataError{Reason: "同花顺日期"}
			}
			mo, _ := strconv.Atoi(mmdd[:2])
			da, _ := strconv.Atoi(mmdd[2:])
			store.Dates = append(store.Dates, fmt.Sprintf("%04d-%02d-%02d", year, mo, da))
			base := idx * 4
			low := parseJQKAInt(prices[base]) / scale
			open := low + parseJQKAInt(prices[base+1])/scale
			high := low + parseJQKAInt(prices[base+2])/scale
			close := low + parseJQKAInt(prices[base+3])/scale
			store.Open = append(store.Open, open)
			store.High = append(store.High, high)
			store.Low = append(store.Low, low)
			store.Close = append(store.Close, close)
			v := parseJQKAInt(vols[idx]) / 100
			store.Volume = append(store.Volume, v)
			store.Factor = append(store.Factor, 1)
		}
	}
	if len(store.Dates) == 0 {
		return nil, &data.InvalidDataError{Reason: "同花顺为空"}
	}
	return store, nil
}

func parseJQKAInt(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}

func fetchJQKAFull(ctx context.Context, http data.HTTPClient, sym data.Symbol, adjustCode string) (*dayStore, error) {
	body, err := http.Get(ctx, jqkaURL(sym, adjustCode), jqkaReferer)
	if err != nil {
		return nil, err
	}
	p, err := parseJQKAJSONP(body)
	if err != nil {
		return nil, err
	}
	return decodeJQKA(p)
}

// applyJQKAFactors 用同花顺 01 前复权收盘重算因子。
func applyJQKAFactors(raw, qfq *dayStore) {
	n := min(len(raw.Dates), len(qfq.Dates))
	for i := 0; i < n; i++ {
		if raw.Dates[i] != qfq.Dates[i] {
			break
		}
		f := 1.0
		if raw.Close[i] > 0 {
			f = qfq.Close[i] / raw.Close[i]
		}
		raw.Factor[i] = f
	}
	if len(qfq.Dates) == len(raw.Dates) {
		return
	}
	// 若长度不一致,按日期 map 对齐
	m := make(map[string]float64, len(qfq.Dates))
	for i, d := range qfq.Dates {
		m[d] = qfq.Close[i]
	}
	for i, d := range raw.Dates {
		qc, ok := m[d]
		if !ok || raw.Close[i] <= 0 {
			continue
		}
		raw.Factor[i] = qc / raw.Close[i]
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
