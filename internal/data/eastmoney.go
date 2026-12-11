package data

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
)

// EastmoneyProvider 东财行情源。
type EastmoneyProvider struct {
	http HTTPClient
}

// NewEastmoneyProvider 构造东财数据源。
func NewEastmoneyProvider(http HTTPClient) *EastmoneyProvider { return &EastmoneyProvider{http: http} }

func (p *EastmoneyProvider) ID() ProviderID { return ProviderEastmoney }

func (p *EastmoneyProvider) Capabilities() map[Capability]bool {
	return map[Capability]bool{
		CapQuotes: true, CapMinute: true, CapSearch: true,
		CapFuturesQuotes: true, CapFuturesMinute: true, CapFuturesSearch: true,
	}
}

func (p *EastmoneyProvider) CanServe(c Capability, sym *Symbol) bool {
	if !p.Capabilities()[c] {
		return false
	}
	if sym == nil || !sym.IsFuture() {
		return true
	}
	return futuresEastmoneySupports(sym.Code)
}

func (p *EastmoneyProvider) FetchQuotes(ctx context.Context, symbols []Symbol) ([]Quote, error) {
	var filtered []Symbol
	for _, s := range symbols {
		if !s.IsFuture() || futuresEastmoneySupports(s.Code) {
			filtered = append(filtered, s)
		}
	}
	if len(filtered) == 0 {
		return nil, nil
	}
	var all []Quote
	for _, part := range chunk(filtered, 80) {
		var secids []string
		for _, s := range part {
			secids = append(secids, s.EastmoneySecid())
		}
		fields := "f1,f2,f3,f4,f5,f6,f8,f12,f13,f14,f15,f16,f17,f18,f28,f108"
		url := "https://push2.eastmoney.com/api/qt/ulist.np/get?fltt=2&secids=" + strings.Join(secids, ",") + "&fields=" + fields
		data, err := p.http.Get(ctx, url, nil)
		if err != nil {
			return nil, err
		}
		q, err := parseEastmoneyQuotes(data, part)
		if err != nil {
			return nil, err
		}
		all = append(all, q...)
	}
	return all, nil
}

func (p *EastmoneyProvider) FetchMinute(ctx context.Context, sym Symbol) (MinuteSeries, error) {
	f1 := "f1,f2,f3,f4,f5,f6,f7,f8,f9,f10,f11,f12,f13"
	f2 := "f51,f52,f53,f54,f55,f56,f57,f58"
	url := "https://push2his.eastmoney.com/api/qt/stock/trends2/get?secid=" + sym.EastmoneySecid() +
		"&fields1=" + f1 + "&fields2=" + f2 + "&iscr=0&ndays=1"
	data, err := p.http.Get(ctx, url, nil)
	if err != nil {
		return MinuteSeries{}, err
	}
	return parseEastmoneyMinute(data, sym)
}

func (p *EastmoneyProvider) Search(ctx context.Context, keyword string) ([]SearchResult, error) {
	url := "https://searchapi.eastmoney.com/api/suggest/get?input=" + encodeQuery(keyword) +
		"&type=14&token=D43BF722C8E33BDC906FB84D85E326E8&count=10"
	data, err := p.http.Get(ctx, url, nil)
	if err != nil {
		return nil, err
	}
	return parseEastmoneySearch(data)
}

func (p *EastmoneyProvider) SearchFutures(ctx context.Context, keyword string) ([]SearchResult, error) {
	url := "https://searchapi.eastmoney.com/api/suggest/get?input=" + encodeQuery(keyword) +
		"&type=14&token=D43BF722C8E33BDC906FB84D85E326E8&count=20"
	data, err := p.http.Get(ctx, url, nil)
	if err != nil {
		return nil, err
	}
	return parseEastmoneyFuturesSearch(data)
}

func (p *EastmoneyProvider) FetchKLine(context.Context, Symbol, KLinePeriod) (KLineSeries, error) {
	return KLineSeries{}, ErrUnsupported
}

func parseEastmoneyQuotes(data []byte, requested []Symbol) ([]Quote, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, &InvalidDataError{Reason: "行情结构"}
	}
	dataNode, _ := root["data"].(map[string]any)
	diff, _ := dataNode["diff"].([]any)
	byKey := make(map[string]Symbol, len(requested))
	for _, s := range requested {
		byKey[s.EastmoneySecid()] = s
	}
	var result []Quote
	for _, itemAny := range diff {
		item, _ := itemAny.(map[string]any)
		code, _ := item["f12"].(string)
		market := int(parseDoubleMust(item["f13"]))
		sym, ok := byKey[strconv.Itoa(market)+"."+code]
		if !ok {
			continue
		}
		prev, _ := parseDouble(item["f18"])
		if settle, ok := parseDouble(item["f28"]); ok && sym.IsFuture() && settle > 0 {
			prev = settle
		}
		price, _ := parseDouble(item["f2"])
		if price <= 0 {
			price = prev
		}
		name, _ := item["f14"].(string)
		if sym.IsFuture() {
			if pr := futuresPreset(sym.Code); pr != nil {
				name = pr.name
			}
		}
		var oi *float64
		var dec *int
		if sym.IsFuture() {
			if v, ok := parseDouble(item["f108"]); ok {
				oi = &v
			}
			if v, ok := parseDouble(item["f1"]); ok {
				d := int(v)
				dec = &d
			}
		}
		var turnover *float64
		if v, ok := parseDouble(item["f8"]); ok {
			turnover = &v
		}
		result = append(result, Quote{
			Symbol: sym, Name: name, Price: price, PrevClose: prev,
			Open: parseDoubleMust(item["f17"]), High: orDefault(parseDoubleMust(item["f15"]), price),
			Low: orDefault(parseDoubleMust(item["f16"]), price), Volume: parseDoubleMust(item["f5"]),
			Amount: parseDoubleMust(item["f6"]), Turnover: turnover, Source: ProviderEastmoney,
			OpenInterest: oi, DecimalsHint: dec,
		})
	}
	return result, nil
}

func parseDoubleMust(v any) float64 {
	f, _ := parseDouble(v)
	return f
}

func orDefault(v, def float64) float64 {
	if v == 0 {
		return def
	}
	return v
}

func parseEastmoneyMinute(data []byte, sym Symbol) (MinuteSeries, error) {
	if sym.IsFuture() {
		return parseEastmoneyFutureMinute(data, sym)
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时结构"}
	}
	node, _ := root["data"].(map[string]any)
	trends, _ := node["trends"].([]any)
	isIndex := sym.Kind() == KindIndex
	var bars []MinuteBar
	var day string
	for _, ln := range trends {
		line, _ := ln.(string)
		f := strings.Split(line, ",")
		if len(f) < 8 || len(f[0]) < 16 {
			continue
		}
		if day == "" {
			day = chinatime.StripDash(f[0][:10])
		}
		hm := strings.Split(f[0][len(f[0])-5:], ":")
		if len(hm) != 2 {
			continue
		}
		h, e1 := strconv.Atoi(hm[0])
		m, e2 := strconv.Atoi(hm[1])
		if e1 != nil || e2 != nil {
			continue
		}
		price, err := strconv.ParseFloat(f[2], 64)
		if err != nil || price <= 0 {
			continue
		}
		idx, ok := AShareMinuteIndex(h, m)
		if !ok {
			continue
		}
		vol, _ := strconv.ParseFloat(f[5], 64)
		avgVal, _ := strconv.ParseFloat(f[7], 64)
		var avg *float64
		if !isIndex && avgVal > 0 {
			avg = &avgVal
		}
		if len(bars) > 0 && bars[len(bars)-1].Index == idx {
			bars = bars[:len(bars)-1]
		}
		bars = append(bars, MinuteBar{Index: idx, Price: price, Volume: vol, AvgPrice: avg})
	}
	if len(bars) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	prev, _ := parseDouble(node["preClose"])
	if prev <= 0 {
		prev = bars[0].Price
	}
	return MinuteSeries{Symbol: sym, PrevClose: prev, Date: day, Bars: bars, Source: ProviderEastmoney}, nil
}

func parseEastmoneyFutureMinute(data []byte, sym Symbol) (MinuteSeries, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时结构"}
	}
	node, _ := root["data"].(map[string]any)
	trends, _ := node["trends"].([]any)
	var segments []Segment
	if raw, ok := node["beticks"].(string); ok {
		nums := strings.Split(raw, "|")
		var ints []int
		for _, n := range nums {
			if v, err := strconv.Atoi(n); err == nil {
				ints = append(ints, v)
			}
		}
		if len(ints) >= 5 && (len(ints)-3)%2 == 0 {
			for i := 3; i+1 < len(ints); i += 2 {
				if ints[i+1] > ints[i] {
					segments = append(segments, Segment{Start: ints[i] / 60, End: ints[i+1] / 60})
				}
			}
		} else if len(ints) >= 3 && ints[2] > ints[0] {
			segments = []Segment{{Start: ints[0] / 60, End: ints[2] / 60}}
		}
	}
	type rawPoint struct {
		minute        int
		price, volume float64
		avg           *float64
	}
	var raws []rawPoint
	var firstDay int
	var firstDate string
	for _, ln := range trends {
		line, _ := ln.(string)
		f := strings.Split(line, ",")
		if len(f) < 8 || len(f[0]) < 16 {
			continue
		}
		datePart := f[0][:10]
		day, ok := eastmoneyDayNumber(datePart)
		if !ok {
			continue
		}
		price, err := strconv.ParseFloat(f[2], 64)
		if err != nil || price <= 0 {
			continue
		}
		hm := strings.Split(f[0][len(f[0])-5:], ":")
		if len(hm) != 2 {
			continue
		}
		h, e1 := strconv.Atoi(hm[0])
		m, e2 := strconv.Atoi(hm[1])
		if e1 != nil || e2 != nil {
			continue
		}
		if firstDay == 0 {
			firstDay = day
			firstDate = chinatime.StripDash(datePart)
		}
		avgVal, _ := strconv.ParseFloat(f[7], 64)
		var avg *float64
		if avgVal > 0 {
			avg = &avgVal
		}
		vol, _ := strconv.ParseFloat(f[5], 64)
		minute := (day-firstDay)*1440 + h*60 + m
		raws = append(raws, rawPoint{minute: minute, price: price, volume: vol, avg: avg})
	}
	if len(raws) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	if len(segments) == 0 {
		last := raws[len(raws)-1].minute
		segments = []Segment{{Start: raws[0].minute, End: max(last, raws[0].minute+1)}}
	}
	shift := 0
	if raws[0].minute < segments[0].Start && raws[0].minute+1440 <= segments[len(segments)-1].End {
		shift = 1440
	}
	axis := MinuteAxis{Segments: segments}
	var bars []MinuteBar
	for _, r := range raws {
		idx, ok := axis.IndexForMinute(r.minute + shift)
		if !ok {
			continue
		}
		if len(bars) > 0 && bars[len(bars)-1].Index == idx {
			bars = bars[:len(bars)-1]
		}
		bars = append(bars, MinuteBar{Index: idx, Price: r.price, Volume: r.volume, AvgPrice: r.avg})
	}
	if len(bars) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "分时为空"}
	}
	prev, _ := parseDouble(node["preSettlement"])
	if prev <= 0 {
		prev, _ = parseDouble(node["preClose"])
	}
	if prev <= 0 {
		prev = bars[0].Price
	}
	var dec *int
	if v, ok := parseDouble(node["decimal"]); ok {
		d := int(v)
		dec = &d
	}
	return MinuteSeries{
		Symbol: sym, PrevClose: prev, Date: firstDate, Bars: bars, Source: ProviderEastmoney,
		Axis: axis, DecimalsHint: dec,
	}, nil
}

func eastmoneyDayNumber(text string) (int, bool) {
	parts := strings.Split(text, "-")
	if len(parts) != 3 {
		return 0, false
	}
	y, e1 := strconv.Atoi(parts[0])
	mo, e2 := strconv.Atoi(parts[1])
	d, e3 := strconv.Atoi(parts[2])
	if e1 != nil || e2 != nil || e3 != nil {
		return 0, false
	}
	// days_from_civil
	if mo <= 2 {
		y--
	}
	era := 0
	if y >= 0 {
		era = y / 400
	} else {
		era = (y - 399) / 400
	}
	yoe := y - era*400
	mp := (mo + 9) % 12
	doy := (153*mp+2)/5 + d - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe, true
}

func parseEastmoneySearch(data []byte) ([]SearchResult, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, &InvalidDataError{Reason: "搜索结构"}
	}
	table, _ := root["QuotationCodeTable"].(map[string]any)
	items, _ := table["Data"].([]any)
	var results []SearchResult
	for _, it := range items {
		item, _ := it.(map[string]any)
		code, _ := item["Code"].(string)
		name, _ := item["Name"].(string)
		mktNum, _ := item["MktNum"].(string)
		var market Market
		switch mktNum {
		case "1":
			market = MarketSH
		case "0":
			if sym, ok := ResolveCode(code); ok && sym.Market == MarketBJ {
				market = MarketBJ
			} else {
				market = MarketSZ
			}
		default:
			continue
		}
		pinyin, _ := item["PinYin"].(string)
		if pinyin == "" {
			pinyin = ""
		}
		results = append(results, SearchResult{
			Symbol: Symbol{market, code}, Name: name, Pinyin: strings.ToUpper(pinyin),
		})
	}
	return results, nil
}

func parseEastmoneyFuturesSearch(data []byte) ([]SearchResult, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, &InvalidDataError{Reason: "搜索结构"}
	}
	table, _ := root["QuotationCodeTable"].(map[string]any)
	items, _ := table["Data"].([]any)
	var results []SearchResult
	for _, it := range items {
		item, _ := it.(map[string]any)
		quoteID, _ := item["QuoteID"].(string)
		name, _ := item["Name"].(string)
		classify, _ := item["Classify"].(string)
		mkt, _ := item["MktNum"].(string)
		isFutures := classify == "Futures" || classify == "UniversalFutures"
		isGlobal := classify == "UniversalIndex" && mkt == "100"
		if (!isFutures && !isGlobal) || !strings.Contains(quoteID, ".") {
			continue
		}
		pinyin, _ := item["PinYin"].(string)
		results = append(results, SearchResult{
			Symbol: Symbol{MarketFuture, quoteID}, Name: name, Pinyin: strings.ToUpper(pinyin),
		})
	}
	return results, nil
}
