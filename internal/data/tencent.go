package data

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

// TencentProvider 腾讯行情源。
type TencentProvider struct {
	http HTTPClient
}

// NewTencentProvider 构造腾讯数据源。
func NewTencentProvider(http HTTPClient) *TencentProvider { return &TencentProvider{http: http} }

func (p *TencentProvider) ID() ProviderID { return ProviderTencent }

func (p *TencentProvider) Capabilities() map[Capability]bool {
	return map[Capability]bool{
		CapQuotes: true, CapMinute: true, CapSearch: true,
		CapFuturesQuotes: true, CapFuturesMinute: true, CapKLine: true,
	}
}

func (p *TencentProvider) CanServe(c Capability, sym *Symbol) bool {
	if !p.Capabilities()[c] {
		return false
	}
	if sym == nil || !sym.IsFuture() {
		return true
	}
	if c == CapKLine {
		return false
	}
	return futuresTencentCode(sym.Code) != ""
}

func (p *TencentProvider) FetchQuotes(ctx context.Context, symbols []Symbol) ([]Quote, error) {
	if len(symbols) == 0 {
		return nil, nil
	}
	var all []Quote
	var globals []Symbol
	for _, s := range symbols {
		if s.IsFuture() && futuresTencentCode(s.Code) != "" {
			globals = append(globals, s)
		}
	}
	if len(globals) > 0 {
		var codes []string
		for _, s := range globals {
			codes = append(codes, futuresTencentCode(s.Code))
		}
		url := "https://qt.gtimg.cn/q=" + strings.Join(codes, ",")
		data, err := p.http.Get(ctx, url, nil)
		if err != nil {
			return nil, err
		}
		text, ok := decodeGBK(data)
		if !ok {
			return nil, &InvalidDataError{Reason: "编码"}
		}
		all = append(all, parseTencentGlobalQuotes(text, globals)...)
	}
	var stocks []Symbol
	for _, s := range symbols {
		if !s.IsFuture() {
			stocks = append(stocks, s)
		}
	}
	for _, part := range chunk(stocks, 60) {
		var list []string
		for _, s := range part {
			list = append(list, s.Full())
		}
		url := "https://qt.gtimg.cn/q=" + strings.Join(list, ",")
		data, err := p.http.Get(ctx, url, nil)
		if err != nil {
			return nil, err
		}
		text, ok := decodeGBK(data)
		if !ok {
			return nil, &InvalidDataError{Reason: "编码"}
		}
		all = append(all, parseTencentQuotes(text)...)
	}
	return all, nil
}

func (p *TencentProvider) FetchKLine(ctx context.Context, sym Symbol, period KLinePeriod) (KLineSeries, error) {
	if sym.IsFuture() || period.IsMinute() {
		return KLineSeries{}, ErrUnsupported
	}
	suffix := ""
	if KLineAdjustFrom(ctx) == AdjustQFQ {
		suffix = ",qfq"
	}
	url := "https://web.ifzq.gtimg.cn/appstock/app/fqkline/get?param=" + sym.Full() + "," + period.TencentKey() + ",,," + strconv.Itoa(KLineFetchCount) + suffix
	data, err := p.http.Get(ctx, url, nil)
	if err != nil {
		return KLineSeries{}, err
	}
	return parseTencentKLine(data, sym, period)
}

func (p *TencentProvider) FetchMinute(ctx context.Context, sym Symbol) (MinuteSeries, error) {
	if sym.IsFuture() {
		quoteCode := futuresTencentCode(sym.Code)
		if quoteCode == "" {
			return MinuteSeries{}, ErrUnsupported
		}
		minuteCode := futuresTencentMinuteCode(sym.Code)
		endpoint := "UsMinute"
		if strings.HasPrefix(quoteCode, "r_hk") {
			endpoint = "HkMinute"
		}
		url := "https://web.ifzq.gtimg.cn/appstock/app/" + endpoint + "/query?code=" + minuteCode
		data, err := p.http.Get(ctx, url, nil)
		if err != nil {
			return MinuteSeries{}, err
		}
		return parseTencentUSMinute(data, sym, minuteCode)
	}
	url := "https://web.ifzq.gtimg.cn/appstock/app/minute/query?code=" + sym.Full()
	data, err := p.http.Get(ctx, url, nil)
	if err != nil {
		return MinuteSeries{}, err
	}
	return parseTencentMinute(data, sym)
}

func (p *TencentProvider) Search(ctx context.Context, keyword string) ([]SearchResult, error) {
	url := "https://smartbox.gtimg.cn/s3/?v=2&q=" + encodeQuery(keyword) + "&t=all"
	data, err := p.http.Get(ctx, url, nil)
	if err != nil {
		return nil, err
	}
	text, ok := decodeText(data)
	if !ok {
		return nil, &InvalidDataError{Reason: "编码"}
	}
	return parseTencentSearch(text), nil
}

func (p *TencentProvider) SearchFutures(context.Context, string) ([]SearchResult, error) {
	return nil, ErrUnsupported
}

func parseTencentKLine(data []byte, sym Symbol, period KLinePeriod) (KLineSeries, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return KLineSeries{}, &InvalidDataError{Reason: "K线结构"}
	}
	all, _ := root["data"].(map[string]any)
	node, _ := all[sym.Full()].(map[string]any)
	key := "qfq" + period.TencentKey()
	adjust := AdjustQFQ
	rows, _ := node[key].([]any)
	if rows == nil {
		adjust = AdjustNone
		rows, _ = node[period.TencentKey()].([]any)
	}
	if len(rows) == 0 {
		return KLineSeries{}, &InvalidDataError{Reason: "K线为空"}
	}
	var bars []KLineBar
	for _, row := range rows {
		r, _ := row.([]any)
		if len(r) < 5 {
			continue
		}
		date, _ := r[0].(string)
		o, ok1 := parseDouble(r[1])
		c, ok2 := parseDouble(r[2])
		h, ok3 := parseDouble(r[3])
		l, ok4 := parseDouble(r[4])
		if !ok1 || !ok2 || !ok3 || !ok4 || c <= 0 || h < l {
			continue
		}
		vol := 0.0
		// A 股指数的日 K 第 6 列同样是成交量(手),两市成交放量 / 缩量依赖它;
		// 腾讯接口不提供指数的成交额,所以成交额保持 0,由上层改用成交量比较。
		if len(r) > 5 {
			if v, ok := parseDouble(r[5]); ok {
				vol = v
			}
		}
		bars = append(bars, KLineBar{Date: date, Open: o, Close: c, High: h, Low: l, Volume: vol})
	}
	if len(bars) == 0 {
		return KLineSeries{}, &InvalidDataError{Reason: "K线为空"}
	}
	return KLineSeries{Symbol: sym, Period: period, Bars: bars, Source: ProviderTencent, Decimals: sym.Kind().Decimals(), Adjust: adjust}, nil
}

func parseTencentQuotes(text string) []Quote {
	var result []Quote
	for _, line := range splitLines(text) {
		if !strings.HasPrefix(line, "v_") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			continue
		}
		key := line[2:eq]
		sym, ok := ParseSymbol(key)
		if !ok {
			continue
		}
		payload := trimPayloadQuotes(line[eq+1:])
		f := strings.Split(payload, "~")
		if len(f) <= 38 {
			continue
		}
		d := func(i int) float64 {
			if i >= len(f) {
				return 0
			}
			v, _ := strconv.ParseFloat(f[i], 64)
			return v
		}
		prev := d(4)
		price := d(3)
		if price <= 0 {
			price = prev
		}
		levels := func(start int) []PriceLevel {
			var lv []PriceLevel
			for n := 0; n < 5; n++ {
				p := d(start + n*2)
				v := d(start + n*2 + 1)
				if p > 0 {
					lv = append(lv, PriceLevel{Price: p, Volume: v})
				}
			}
			return lv
		}
		high := d(33)
		if high == 0 {
			high = d(41)
		}
		if high == 0 {
			high = price
		}
		low := d(34)
		if low == 0 {
			low = d(42)
		}
		if low == 0 {
			low = price
		}
		vol := d(36)
		if vol == 0 {
			vol = d(6)
		}
		var qt time.Time
		if t, ok := chinatime.ParseCompact(f[30]); ok {
			qt = t
		}
		result = append(result, Quote{
			Symbol: sym, Name: f[1], Price: price, PrevClose: prev, Open: d(5),
			High: high, Low: low, Volume: vol, Amount: d(37) * 10000, Turnover: floatPtr(d(38)),
			Bids: levels(9), Asks: levels(19), Time: qt, Source: ProviderTencent,
		})
	}
	return result
}

func parseTencentGlobalQuotes(text string, requested []Symbol) []Quote {
	var result []Quote
	for _, line := range splitLines(text) {
		if !strings.HasPrefix(line, "v_") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			continue
		}
		key := line[2:eq]
		sym := futuresSymbolByTencentKey(key, requested)
		if sym == nil {
			continue
		}
		payload := trimPayloadQuotes(line[eq+1:])
		f := strings.Split(payload, "~")
		if len(f) <= 34 {
			continue
		}
		d := func(i int) float64 {
			if i >= len(f) {
				return 0
			}
			v, _ := strconv.ParseFloat(f[i], 64)
			return v
		}
		prev := d(4)
		price := d(3)
		if price <= 0 {
			price = prev
		}
		name := f[1]
		if p := futuresPreset(sym.Code); p != nil {
			name = p.name
		}
		var qt time.Time
		if t, ok := parseEasternTime(f[30]); ok {
			qt = t
		}
		result = append(result, Quote{
			Symbol: *sym, Name: name, Price: price, PrevClose: prev, Open: d(5),
			High: d(33), Low: d(34), Volume: d(6), Source: ProviderTencent, Time: qt,
			DecimalsHint: intPtr(2),
		})
	}
	return result
}

func parseEasternTime(text string) (time.Time, bool) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		loc = time.FixedZone("EST", -5*3600)
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(text), loc)
	return t, err == nil
}

func parseTencentUSMinute(data []byte, sym Symbol, code string) (MinuteSeries, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时结构"}
	}
	dataNode, _ := root["data"].(map[string]any)
	node, _ := dataNode[code].(map[string]any)
	inner, _ := node["data"].(map[string]any)
	lines, _ := inner["data"].([]any)
	if len(lines) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	prevClose := 0.0
	if qt, ok := node["qt"].(map[string]any); ok {
		if arr, ok := qt[code].([]any); ok && len(arr) > 4 {
			prevClose, _ = parseDouble(arr[4])
		}
	}
	axis := MinuteAxis{Segments: []Segment{{Start: 9*60 + 30, End: 16 * 60}}}
	var bars []MinuteBar
	lastCum := 0.0
	for _, ln := range lines {
		line, _ := ln.(string)
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		hhmm, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		price, _ := strconv.ParseFloat(parts[1], 64)
		if price <= 0 {
			continue
		}
		minute := hhmm/100*60 + hhmm%100
		idx, ok := axis.IndexForMinute(minute)
		if !ok {
			continue
		}
		cum, _ := strconv.ParseFloat(parts[2], 64)
		if cum == 0 {
			cum = lastCum
		}
		vol := cum - lastCum
		if vol < 0 {
			vol = 0
		}
		if cum > lastCum {
			lastCum = cum
		}
		if len(bars) > 0 && bars[len(bars)-1].Index == idx {
			bars = bars[:len(bars)-1]
		}
		bars = append(bars, MinuteBar{Index: idx, Price: price, Volume: vol})
	}
	if len(bars) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	if prevClose <= 0 {
		prevClose = bars[0].Price
	}
	date, _ := inner["date"].(string)
	return MinuteSeries{
		Symbol: sym, PrevClose: prevClose, Date: date, Bars: bars, Source: ProviderTencent,
		Axis: axis, DecimalsHint: intPtr(2),
	}, nil
}

func parseTencentMinute(data []byte, sym Symbol) (MinuteSeries, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时结构"}
	}
	dataNode, _ := root["data"].(map[string]any)
	node, _ := dataNode[sym.Full()].(map[string]any)
	inner, _ := node["data"].(map[string]any)
	lines, _ := inner["data"].([]any)
	if len(lines) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	prevClose := 0.0
	if qt, ok := node["qt"].(map[string]any); ok {
		if arr, ok := qt[sym.Full()].([]any); ok && len(arr) > 4 {
			prevClose, _ = parseDouble(arr[4])
		}
	}
	isIndex := sym.Kind() == KindIndex
	var bars []MinuteBar
	lastCum := 0.0
	for _, ln := range lines {
		line, _ := ln.(string)
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		hhmm, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		price, _ := strconv.ParseFloat(parts[1], 64)
		if price <= 0 {
			continue
		}
		idx, ok := AShareMinuteIndex(hhmm/100, hhmm%100)
		if !ok {
			continue
		}
		cum, _ := strconv.ParseFloat(parts[2], 64)
		if cum == 0 {
			cum = lastCum
		}
		vol := cum - lastCum
		if vol < 0 {
			vol = 0
		}
		if cum > lastCum {
			lastCum = cum
		}
		var avg *float64
		if !isIndex && len(parts) >= 4 {
			if amount, err := strconv.ParseFloat(parts[3], 64); err == nil && cum > 0 {
				a := amount / (cum * 100)
				avg = &a
			}
		}
		if len(bars) > 0 && bars[len(bars)-1].Index == idx {
			bars = bars[:len(bars)-1]
		}
		bars = append(bars, MinuteBar{Index: idx, Price: price, Volume: vol, AvgPrice: avg})
	}
	if len(bars) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	if prevClose <= 0 {
		prevClose = bars[0].Price
	}
	date, _ := inner["date"].(string)
	return MinuteSeries{Symbol: sym, PrevClose: prevClose, Date: date, Bars: bars, Source: ProviderTencent}, nil
}

func parseTencentSearch(text string) []SearchResult {
	first := strings.IndexByte(text, '"')
	last := strings.LastIndexByte(text, '"')
	if first < 0 || last <= first {
		return nil
	}
	payload := text[first+1 : last]
	if payload == "N" || payload == "" {
		return nil
	}
	wrapped := `"` + payload + `"`
	var decoded string
	if err := json.Unmarshal([]byte(wrapped), &decoded); err != nil {
		decoded = payload
	}
	var results []SearchResult
	for _, entry := range strings.Split(decoded, "^") {
		f := strings.Split(entry, "~")
		if len(f) < 5 {
			continue
		}
		m := Market(strings.ToLower(f[0]))
		if m != MarketSH && m != MarketSZ && m != MarketBJ {
			continue
		}
		tp := f[4]
		if !strings.HasPrefix(tp, "GP") && !strings.HasPrefix(tp, "ZS") && !strings.HasPrefix(tp, "ETF") {
			continue
		}
		results = append(results, SearchResult{
			Symbol: Symbol{m, f[1]}, Name: f[2], Pinyin: strings.ToUpper(f[3]),
		})
	}
	return results
}
