package data

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

// SinaProvider 新浪行情源。
type SinaProvider struct {
	http HTTPClient
}

// NewSinaProvider 构造新浪数据源。
func NewSinaProvider(http HTTPClient) *SinaProvider { return &SinaProvider{http: http} }

func (p *SinaProvider) ID() ProviderID { return ProviderSina }

func (p *SinaProvider) Capabilities() map[Capability]bool {
	return map[Capability]bool{
		CapQuotes: true, CapMinute: true, CapSearch: true,
		CapFuturesQuotes: true, CapFuturesMinute: true, CapFuturesSearch: true, CapKLine: true,
	}
}

func (p *SinaProvider) CanServe(c Capability, sym *Symbol) bool {
	if !p.Capabilities()[c] {
		return false
	}
	if sym == nil || !sym.IsFuture() {
		return true
	}
	m, ok := futuresSinaMapping(sym.Code)
	if !ok {
		return false
	}
	switch c {
	case CapFuturesMinute:
		return strings.HasPrefix(m.code, "nf_") || strings.HasPrefix(m.code, "hf_")
	case CapKLine:
		return strings.HasPrefix(m.code, "nf_") || strings.HasPrefix(m.code, "hf_") || strings.HasPrefix(m.code, "gb_")
	default:
		return true
	}
}

func (p *SinaProvider) FetchQuotes(ctx context.Context, symbols []Symbol) ([]Quote, error) {
	if len(symbols) == 0 {
		return nil, nil
	}
	var futures, stocks []Symbol
	for _, s := range symbols {
		if s.IsFuture() {
			futures = append(futures, s)
		} else {
			stocks = append(stocks, s)
		}
	}
	var all []Quote
	if len(futures) > 0 {
		q, err := p.fetchFuturesQuotes(ctx, futures)
		if err != nil {
			return nil, err
		}
		all = append(all, q...)
	}
	for _, part := range chunk(stocks, 60) {
		var list []string
		for _, s := range part {
			list = append(list, s.Full())
		}
		url := "https://hq.sinajs.cn/list=" + strings.Join(list, ",")
		data, err := p.http.Get(ctx, url, sinaReferer)
		if err != nil {
			return nil, err
		}
		text, ok := decodeGBK(data)
		if !ok {
			return nil, &InvalidDataError{Reason: "编码"}
		}
		all = append(all, parseSinaQuotes(text)...)
	}
	return all, nil
}

func (p *SinaProvider) fetchFuturesQuotes(ctx context.Context, symbols []Symbol) ([]Quote, error) {
	var mapped []Symbol
	for _, s := range symbols {
		if _, ok := futuresSinaMapping(s.Code); ok {
			mapped = append(mapped, s)
		}
	}
	if len(mapped) == 0 {
		return nil, nil
	}
	var codes []string
	for _, s := range mapped {
		if m, ok := futuresSinaMapping(s.Code); ok {
			codes = append(codes, m.code)
		}
	}
	url := "https://hq.sinajs.cn/list=" + strings.Join(codes, ",")
	data, err := p.http.Get(ctx, url, sinaReferer)
	if err != nil {
		return nil, err
	}
	text, ok := decodeGBK(data)
	if !ok {
		return nil, &InvalidDataError{Reason: "编码"}
	}
	return parseSinaFuturesQuotes(text, mapped), nil
}

func (p *SinaProvider) FetchMinute(ctx context.Context, sym Symbol) (MinuteSeries, error) {
	if !sym.IsFuture() {
		url := "https://quotes.sina.cn/cn/api/jsonp_v2.php/var%20t=/CN_MarketDataService.getKLineData?symbol=" + sym.Full() + "&scale=1&ma=no&datalen=250"
		data, err := p.get(ctx, url)
		if err != nil {
			return MinuteSeries{}, err
		}
		return parseSinaAShareMinute(data, sym)
	}
	m, ok := futuresSinaMapping(sym.Code)
	if !ok {
		return MinuteSeries{}, ErrUnsupported
	}
	key := strings.TrimPrefix(m.code, "nf_")
	key = strings.TrimPrefix(key, "hf_")
	if strings.HasPrefix(m.code, "nf_") {
		key = strings.TrimPrefix(m.code, "nf_")
		url := "https://stock2.finance.sina.com.cn/futures/api/jsonp.php/var%20t=/InnerFuturesNewService.getMinLine?symbol=" + key
		data, err := p.get(ctx, url)
		if err != nil {
			return MinuteSeries{}, err
		}
		return parseSinaFuturesMinute(data, sym, key)
	}
	if strings.HasPrefix(m.code, "hf_") {
		key = strings.TrimPrefix(m.code, "hf_")
		url := "https://stock2.finance.sina.com.cn/futures/api/jsonp.php/var%20t=/GlobalFuturesService.getGlobalFuturesMinLine?symbol=" + key
		data, err := p.get(ctx, url)
		if err != nil {
			return MinuteSeries{}, err
		}
		return parseSinaGlobalFuturesMinute(data, sym, m.scale)
	}
	return MinuteSeries{}, ErrUnsupported
}

func (p *SinaProvider) FetchKLine(ctx context.Context, sym Symbol, period KLinePeriod) (KLineSeries, error) {
	if !sym.IsFuture() {
		scale := map[KLinePeriod]int{PeriodDay: 240, PeriodWeek: 1200, PeriodMonth: 7200}[period]
		if m := period.MinuteScale(); m > 0 {
			scale = m
		}
		if scale == 0 {
			scale = 240
		}
		url := "https://quotes.sina.cn/cn/api/jsonp_v2.php/var%20t=/CN_MarketDataService.getKLineData?symbol=" + sym.Full() +
			"&scale=" + strconv.Itoa(scale) + "&ma=no&datalen=" + strconv.Itoa(KLineFetchCount)
		data, err := p.get(ctx, url)
		if err != nil {
			return KLineSeries{}, err
		}
		return parseSinaKLine(data, sym, period, sinaLayoutAShare, 1)
	}
	if period.IsMinute() {
		return KLineSeries{}, ErrUnsupported // 期货 / 全球指数暂无分钟 K 线
	}
	m, ok := futuresSinaMapping(sym.Code)
	if !ok {
		return KLineSeries{}, ErrUnsupported
	}
	if strings.HasPrefix(m.code, "nf_") {
		key := strings.TrimPrefix(m.code, "nf_")
		url := "https://stock2.finance.sina.com.cn/futures/api/json.php/InnerFuturesNewService.getDailyKLine?symbol=" + key
		data, err := p.get(ctx, url)
		if err != nil {
			return KLineSeries{}, err
		}
		return parseSinaKLine(data, sym, period, sinaLayoutDomesticFutures, 1)
	}
	if strings.HasPrefix(m.code, "hf_") {
		key := strings.TrimPrefix(m.code, "hf_")
		url := "https://stock2.finance.sina.com.cn/futures/api/jsonp.php/var%20t=/GlobalFuturesService.getGlobalFuturesDailyKLine?symbol=" + key
		data, err := p.get(ctx, url)
		if err != nil {
			return KLineSeries{}, err
		}
		return parseSinaKLine(data, sym, period, sinaLayoutGlobalFutures, m.scale)
	}
	if strings.HasPrefix(m.code, "gb_") {
		key := strings.TrimPrefix(m.code, "gb_")
		us := "." + strings.ReplaceAll(key, "$", "")
		url := "https://stock.finance.sina.com.cn/usstock/api/jsonp.php/var%20t=/US_MinKService.getDailyK?symbol=" + us
		data, err := p.get(ctx, url)
		if err != nil {
			return KLineSeries{}, err
		}
		return parseSinaKLine(data, sym, period, sinaLayoutUSIndex, 1)
	}
	return KLineSeries{}, ErrUnsupported
}

func (p *SinaProvider) Search(ctx context.Context, keyword string) ([]SearchResult, error) {
	url := "https://suggest3.sinajs.cn/suggest/type=11,12,13,14,15&key=" + encodeQuery(keyword)
	data, err := p.http.Get(ctx, url, sinaReferer)
	if err != nil {
		return nil, err
	}
	text, ok := decodeGBK(data)
	if !ok {
		return nil, &InvalidDataError{Reason: "编码"}
	}
	return parseSinaSearch(text), nil
}

func (p *SinaProvider) SearchFutures(_ context.Context, keyword string) ([]SearchResult, error) {
	return SearchFuturesCatalog(keyword), nil
}

func (p *SinaProvider) get(ctx context.Context, url string) ([]byte, error) {
	return p.http.Get(ctx, url, sinaReferer)
}

func parseSinaQuotes(text string) []Quote {
	const prefix = "var hq_str_"
	var result []Quote
	for _, line := range splitLines(text) {
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			continue
		}
		key := line[len(prefix):eq]
		sym, ok := ParseSymbol(key)
		if !ok {
			continue
		}
		payload := trimPayloadQuotes(line[eq+1:])
		if payload == "" {
			continue
		}
		f := strings.Split(payload, ",")
		if len(f) <= 31 {
			continue
		}
		d := func(i int) float64 {
			if i >= len(f) {
				return 0
			}
			v, _ := strconv.ParseFloat(f[i], 64)
			return v
		}
		prev := d(2)
		price := d(3)
		if price <= 0 {
			price = prev
		}
		volDiv := 100.0
		if sym.Kind() == KindIndex {
			volDiv = 1
		}
		levels := func(start int) []PriceLevel {
			var lv []PriceLevel
			for n := 0; n < 5; n++ {
				v := d(start + n*2)
				pv := d(start + n*2 + 1)
				if pv > 0 {
					lv = append(lv, PriceLevel{Price: pv, Volume: v / 100})
				}
			}
			return lv
		}
		var qt time.Time
		if t, ok := chinatime.ParseDayTime(f[30], f[31]); ok {
			qt = t
		}
		result = append(result, Quote{
			Symbol: sym, Name: f[0], Price: price, PrevClose: prev, Open: d(1),
			High: d(4), Low: d(5), Volume: d(8) / volDiv, Amount: d(9),
			Bids: levels(10), Asks: levels(20), Time: qt, Source: ProviderSina,
		})
	}
	return result
}

func parseSinaSearch(text string) []SearchResult {
	first := strings.IndexByte(text, '"')
	last := strings.LastIndexByte(text, '"')
	if first < 0 || last <= first {
		return nil
	}
	payload := text[first+1 : last]
	var results []SearchResult
	for _, entry := range strings.Split(payload, ";") {
		f := strings.Split(entry, ",")
		if len(f) < 4 {
			continue
		}
		sym, ok := ParseSymbol(f[3])
		if !ok {
			continue
		}
		if f[1] != "11" && f[1] != "12" && f[1] != "14" {
			continue
		}
		if f[1] == "14" && sym.Kind() != KindETF {
			continue
		}
		results = append(results, SearchResult{Symbol: sym, Name: f[0], Pinyin: ""})
	}
	return results
}

func inferSinaDecimals(price float64) int {
	switch {
	case price >= 10000:
		return 0
	case price >= 1000:
		return 1
	case price >= 10:
		return 2
	case price >= 1:
		return 3
	default:
		return 4
	}
}

func parseSinaFuturesQuotes(text string, requested []Symbol) []Quote {
	const prefix = "var hq_str_"
	var result []Quote
	for _, line := range splitLines(text) {
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			continue
		}
		key := line[len(prefix):eq]
		sym, scale := futuresSymbolBySinaKey(key, requested)
		if sym == nil {
			continue
		}
		payload := trimPayloadQuotes(line[eq+1:])
		if payload == "" {
			continue
		}
		f := strings.Split(payload, ",")
		d := func(i int) float64 {
			if i >= len(f) {
				return 0
			}
			v, _ := strconv.ParseFloat(f[i], 64)
			return v
		}
		presetName := ""
		if pr := futuresPreset(sym.Code); pr != nil {
			presetName = pr.name
		}
		kl := strings.ToLower(key)
		var q Quote
		switch {
		case strings.HasPrefix(kl, "nf_"):
			if len(f) <= 14 {
				continue
			}
			prev := d(10)
			if prev <= 0 {
				prev = d(5)
			}
			price := d(8)
			if price <= 0 {
				price = prev
			}
			name := presetName
			if name == "" {
				name = f[0]
			}
			oi := d(13)
			q = Quote{Symbol: *sym, Name: name, Price: price, PrevClose: prev, Open: d(2),
				High: d(3), Low: d(4), Volume: d(14), OpenInterest: &oi, Source: ProviderSina,
				DecimalsHint: intPtr(inferSinaDecimals(price))}
		case strings.HasPrefix(kl, "gb_"):
			if len(f) <= 10 {
				continue
			}
			rnd := func(v float64) float64 { return float64(int(v*100+0.5)) / 100 }
			price := rnd(d(1))
			prev := rnd(d(26))
			if prev <= 0 {
				prev = price - rnd(d(4))
			}
			name := presetName
			if name == "" {
				name = f[0]
			}
			var qt time.Time
			if t, ok := chinatime.ParseCompact(f[3]); ok {
				qt = t
			}
			q = Quote{Symbol: *sym, Name: name, Price: price, PrevClose: prev, Open: rnd(d(5)),
				High: rnd(d(6)), Low: rnd(d(7)), Volume: d(10), Time: qt, Source: ProviderSina,
				DecimalsHint: intPtr(2)}
		case strings.HasPrefix(kl, "znb_"):
			if len(f) <= 11 {
				continue
			}
			prev := d(9)
			price := d(1)
			if price <= 0 {
				price = prev
			}
			name := presetName
			if name == "" {
				name = f[0]
			}
			var qt time.Time
			if len(f) > 7 {
				if t, ok := chinatime.ParseDayTime(f[6], f[7]); ok {
					qt = t
				}
			}
			q = Quote{Symbol: *sym, Name: name, Price: price, PrevClose: prev, Open: d(8),
				High: d(10), Low: d(11), Source: ProviderSina, Time: qt, DecimalsHint: intPtr(2)}
		default:
			if len(f) <= 13 {
				continue
			}
			prev := d(7) * scale
			price := d(0) * scale
			if price <= 0 {
				price = prev
			}
			name := presetName
			if name == "" {
				name = f[13]
			}
			q = Quote{Symbol: *sym, Name: name, Price: price, PrevClose: prev, Open: d(8) * scale,
				High: d(4) * scale, Low: d(5) * scale, Volume: d(14), Source: ProviderSina,
				DecimalsHint: intPtr(inferSinaDecimals(price))}
		}
		result = append(result, q)
	}
	return result
}

func jsonpInnerJSON(text string) (string, bool) {
	open := strings.Index(text, "var t=(")
	if open < 0 {
		open = strings.Index(text, "[")
		if open < 0 {
			return "", false
		}
		close := strings.LastIndexByte(text, ']')
		if close <= open {
			return "", false
		}
		return text[open : close+1], true
	}
	close := strings.LastIndexByte(text, ')')
	if close <= open {
		return "", false
	}
	return text[open+7 : close], true
}

func parseSinaFuturesMinute(data []byte, sym Symbol, sinaKey string) (MinuteSeries, error) {
	text, ok := decodeText(data)
	if !ok {
		text = string(data)
	}
	jsonText, ok := jsonpInnerJSON(text)
	if !ok {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时结构"}
	}
	var rows [][]any
	if err := json.Unmarshal([]byte(jsonText), &rows); err != nil || len(rows) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	hm := func(row []any) (int, bool) {
		t, _ := row[0].(string)
		parts := strings.Split(t, ":")
		if len(parts) != 2 {
			return 0, false
		}
		h, e1 := strconv.Atoi(parts[0])
		m, e2 := strconv.Atoi(parts[1])
		if e1 != nil || e2 != nil {
			return 0, false
		}
		return h*60 + m, true
	}
	firstMinute, ok := hm(rows[0])
	if !ok {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时时间"}
	}
	hasNight := firstMinute >= 21*60
	product := ""
	for _, r := range sinaKey {
		if unicode.IsLetter(r) {
			product += string(unicode.ToLower(r))
		} else {
			break
		}
	}
	nightEnd := -1
	if hasNight {
		nightEnd = futuresNightEnd(product, true)
		if nightEnd < 0 {
			nightEnd = 23 * 60
		}
	}
	axis := futuresDomesticAxis(nightEnd)
	var bars []MinuteBar
	wrap, previous := 0, firstMinute
	for _, row := range rows {
		m, ok := hm(row)
		if !ok || len(row) < 4 {
			continue
		}
		priceStr, _ := row[1].(string)
		price, err := strconv.ParseFloat(priceStr, 64)
		if err != nil || price <= 0 {
			continue
		}
		if m < previous {
			wrap += 1440
		}
		previous = m
		idx, ok := axis.IndexForMinute(m + wrap)
		if !ok {
			continue
		}
		avgStr, _ := row[2].(string)
		avg, _ := strconv.ParseFloat(avgStr, 64)
		volStr, _ := row[3].(string)
		vol, _ := strconv.ParseFloat(volStr, 64)
		var avgP *float64
		if avg > 0 {
			avgP = &avg
		}
		if len(bars) > 0 && bars[len(bars)-1].Index == idx {
			bars = bars[:len(bars)-1]
		}
		bars = append(bars, MinuteBar{Index: idx, Price: price, Volume: vol, AvgPrice: avgP})
	}
	if len(bars) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	prev := 0.0
	if len(rows[0]) > 5 {
		if s, ok := rows[0][5].(string); ok {
			prev, _ = strconv.ParseFloat(s, 64)
		}
	}
	if prev <= 0 {
		prev = bars[0].Price
	}
	var day string
	if len(rows[0]) > 6 {
		if d, ok := rows[0][6].(string); ok {
			day = chinatime.StripDash(d)
		}
	}
	return MinuteSeries{
		Symbol: sym, PrevClose: prev, Date: day, Bars: bars, Source: ProviderSina,
		Axis: axis, DecimalsHint: intPtr(inferSinaDecimals(bars[0].Price)),
	}, nil
}

func parseSinaGlobalFuturesMinute(data []byte, sym Symbol, scale float64) (MinuteSeries, error) {
	text, ok := decodeText(data)
	if !ok {
		text = string(data)
	}
	jsonText, ok := jsonpInnerJSON(text)
	if !ok {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时结构"}
	}
	var root map[string]any
	if err := json.Unmarshal([]byte(jsonText), &root); err != nil {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	rows, _ := root["minLine_1d"].([]any)
	if len(rows) <= 1 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	head, _ := rows[0].([]any)
	if len(head) < 10 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	exchange, _ := head[2].(string)
	prevStr, _ := head[1].(string)
	prev, _ := strconv.ParseFloat(prevStr, 64)
	prev *= scale
	minuteOf := func(row []any) (int, int, bool) {
		stamp, _ := row[len(row)-1].(string)
		if len(stamp) < 16 {
			return 0, 0, false
		}
		parts := strings.SplitN(stamp, " ", 2)
		if len(parts) != 2 {
			return 0, 0, false
		}
		dn, ok := eastmoneyDayNumber(parts[0])
		if !ok {
			return 0, 0, false
		}
		hm := strings.Split(parts[1], ":")
		if len(hm) < 2 {
			return 0, 0, false
		}
		h, e1 := strconv.Atoi(hm[0])
		m, e2 := strconv.Atoi(hm[1])
		if e1 != nil || e2 != nil {
			return 0, 0, false
		}
		return dn, h*60 + m, true
	}
	firstDay, firstMin, ok := minuteOf(head)
	if !ok {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时时间"}
	}
	length := 1380
	if strings.EqualFold(exchange, "lme") || strings.EqualFold(exchange, "ice") {
		length = 1140
	}
	axis := MinuteAxis{Segments: []Segment{{Start: firstMin, End: firstMin + length}}}
	var bars []MinuteBar
	for i, rowAny := range rows {
		row, _ := rowAny.([]any)
		day, minute, ok := minuteOf(row)
		if !ok {
			continue
		}
		priceIndex, volIndex, avgIndex := 1, 2, 4
		if i == 0 {
			priceIndex, volIndex, avgIndex = 5, 6, 8
		}
		if len(row) <= avgIndex {
			continue
		}
		rawStr, _ := row[priceIndex].(string)
		raw, err := strconv.ParseFloat(rawStr, 64)
		if err != nil || raw <= 0 {
			continue
		}
		absMin := (day-firstDay)*1440 + minute
		idx, ok := axis.IndexForMinute(absMin)
		if !ok {
			continue
		}
		avgStr, _ := row[avgIndex].(string)
		avg, _ := strconv.ParseFloat(avgStr, 64)
		avg *= scale
		volStr, _ := row[volIndex].(string)
		vol, _ := strconv.ParseFloat(volStr, 64)
		var avgP *float64
		if avg > 0 {
			avgP = &avg
		}
		if len(bars) > 0 && bars[len(bars)-1].Index == idx {
			bars = bars[:len(bars)-1]
		}
		bars = append(bars, MinuteBar{Index: idx, Price: raw * scale, Volume: vol, AvgPrice: avgP})
	}
	if len(bars) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	dateStr, _ := head[0].(string)
	date := chinatime.StripDash(dateStr)
	if prev <= 0 {
		prev = bars[0].Price
	}
	return MinuteSeries{
		Symbol: sym, PrevClose: prev, Date: date, Bars: bars, Source: ProviderSina,
		Axis: axis, DecimalsHint: intPtr(inferSinaDecimals(bars[0].Price)),
	}, nil
}

func parseSinaAShareMinute(data []byte, sym Symbol) (MinuteSeries, error) {
	text, ok := decodeText(data)
	if !ok {
		text = string(data)
	}
	jsonText, ok := jsonpInnerJSON(text)
	if !ok {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时结构"}
	}
	var rows []map[string]string
	if err := json.Unmarshal([]byte(jsonText), &rows); err != nil || len(rows) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	lastDay := rows[len(rows)-1]["day"]
	if len(lastDay) >= 10 {
		lastDay = lastDay[:10]
	}
	isIndex := sym.Kind() == KindIndex
	var bars []MinuteBar
	cumVol, cumAmt := 0.0, 0.0
	var firstOpen *float64
	for _, row := range rows {
		day := row["day"]
		if !strings.HasPrefix(day, lastDay) || len(day) < 16 {
			continue
		}
		price, err := strconv.ParseFloat(row["close"], 64)
		if err != nil || price <= 0 {
			continue
		}
		hmPart := day[11:16]
		parts := strings.Split(hmPart, ":")
		if len(parts) != 2 {
			continue
		}
		h, e1 := strconv.Atoi(parts[0])
		m, e2 := strconv.Atoi(parts[1])
		if e1 != nil || e2 != nil {
			continue
		}
		idx, ok := AShareMinuteIndex(h, m)
		if !ok {
			continue
		}
		if firstOpen == nil {
			if o, err := strconv.ParseFloat(row["open"], 64); err == nil {
				firstOpen = &o
			}
		}
		shares, _ := strconv.ParseFloat(row["volume"], 64)
		amount, _ := strconv.ParseFloat(row["amount"], 64)
		cumVol += shares
		cumAmt += amount
		vol := shares
		if !isIndex {
			vol = shares / 100
		}
		var avg *float64
		if !isIndex && cumVol > 0 {
			a := cumAmt / cumVol
			avg = &a
		}
		if len(bars) > 0 && bars[len(bars)-1].Index == idx {
			bars = bars[:len(bars)-1]
		}
		bars = append(bars, MinuteBar{Index: idx, Price: price, Volume: vol, AvgPrice: avg})
	}
	if len(bars) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	prev := bars[0].Price
	if firstOpen != nil {
		prev = *firstOpen
	}
	return MinuteSeries{
		Symbol: sym, PrevClose: prev, Date: chinatime.StripDash(lastDay), Bars: bars, Source: ProviderSina,
	}, nil
}
