package data

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"sync"
	"time"
)

// YahooProvider 雅虎财经源(全球指数与外盘期货兜底)。
type YahooProvider struct {
	http HTTPClient
}

// NewYahooProvider 构造雅虎数据源。
func NewYahooProvider(http HTTPClient) *YahooProvider { return &YahooProvider{http: http} }

func (p *YahooProvider) ID() ProviderID { return ProviderYahoo }

func (p *YahooProvider) Capabilities() map[Capability]bool {
	return map[Capability]bool{CapFuturesQuotes: true, CapFuturesMinute: true, CapKLine: true}
}

func (p *YahooProvider) CanServe(c Capability, sym *Symbol) bool {
	if !p.Capabilities()[c] {
		return false
	}
	if sym == nil {
		return true
	}
	return sym.IsFuture() && futuresYahooCode(sym.Code) != ""
}

func (p *YahooProvider) FetchQuotes(ctx context.Context, symbols []Symbol) ([]Quote, error) {
	var targets []Symbol
	for _, s := range symbols {
		if p.CanServe(CapFuturesQuotes, &s) {
			targets = append(targets, s)
		}
	}
	if len(targets) == 0 {
		return nil, nil
	}
	type item struct {
		q   Quote
		err error
	}
	ch := make(chan item, len(targets))
	var wg sync.WaitGroup
	for _, sym := range targets {
		wg.Add(1)
		go func(s Symbol) {
			defer wg.Done()
			code := futuresYahooCode(s.Code)
			data, err := fetchYahooChart(ctx, p.http, code, "5m", "1d")
			if err != nil {
				ch <- item{err: err}
				return
			}
			q, err := parseYahooQuote(data, s)
			ch <- item{q: q, err: err}
		}(sym)
	}
	wg.Wait()
	close(ch)
	var quotes []Quote
	var lastErr error
	for it := range ch {
		if it.err != nil {
			lastErr = it.err
			continue
		}
		quotes = append(quotes, it.q)
	}
	if len(quotes) == 0 && lastErr != nil {
		return nil, lastErr
	}
	return quotes, nil
}

func (p *YahooProvider) FetchMinute(ctx context.Context, sym Symbol) (MinuteSeries, error) {
	code := futuresYahooCode(sym.Code)
	if code == "" {
		return MinuteSeries{}, ErrUnsupported
	}
	data, err := fetchYahooChart(ctx, p.http, code, "1m", "1d")
	if err != nil {
		return MinuteSeries{}, err
	}
	return parseYahooMinute(data, sym)
}

func (p *YahooProvider) FetchKLine(ctx context.Context, sym Symbol, period KLinePeriod) (KLineSeries, error) {
	if period.IsMinute() {
		return KLineSeries{}, ErrUnsupported
	}
	code := futuresYahooCode(sym.Code)
	if code == "" {
		return KLineSeries{}, ErrUnsupported
	}
	interval, rng := "1d", "2y"
	switch period {
	case PeriodWeek:
		interval, rng = "1wk", "6y"
	case PeriodMonth:
		interval, rng = "1mo", "max"
	}
	data, err := fetchYahooChart(ctx, p.http, code, interval, rng)
	if err != nil {
		return KLineSeries{}, err
	}
	return parseYahooKLine(data, sym, period)
}

func (p *YahooProvider) Search(context.Context, string) ([]SearchResult, error) {
	return nil, ErrUnsupported
}
func (p *YahooProvider) SearchFutures(context.Context, string) ([]SearchResult, error) {
	return nil, ErrUnsupported
}

func fetchYahooChart(ctx context.Context, http HTTPClient, code, interval, rng string) ([]byte, error) {
	encoded := urlPathEscapeYahoo(code)
	var lastErr error
	for _, host := range []string{"query1", "query2"} {
		url := "https://" + host + ".finance.yahoo.com/v8/finance/chart/" + encoded + "?interval=" + interval + "&range=" + rng
		data, err := http.Get(ctx, url, nil)
		if err == nil {
			return data, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = ErrEmptyResponse
	}
	return nil, lastErr
}

func urlPathEscapeYahoo(code string) string {
	// 与 Swift 一致:字母数字及 -._
	var b strings.Builder
	for _, r := range code {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '.' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteString(encodeQuery(string(r)))
		}
	}
	return b.String()
}

type yahooChart struct {
	price, prevClose, dayHigh, dayLow, volume float64
	marketTime                                time.Time
	hasMarketTime                             bool
	gmtOffset                                 int
	regularStart, regularEnd                  int
	timestamps                                []int
	opens, highs, lows, closes, volumes       []*float64
}

func parseYahooChart(data []byte) (yahooChart, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return yahooChart{}, &InvalidDataError{Reason: "雅虎结构"}
	}
	chart, _ := root["chart"].(map[string]any)
	results, _ := chart["result"].([]any)
	if len(results) == 0 {
		return yahooChart{}, &InvalidDataError{Reason: "雅虎结构"}
	}
	result, _ := results[0].(map[string]any)
	meta, _ := result["meta"].(map[string]any)
	if meta == nil {
		return yahooChart{}, &InvalidDataError{Reason: "雅虎结构"}
	}
	var stamps []int
	for _, v := range result["timestamp"].([]any) {
		if f, ok := parseDouble(v); ok {
			stamps = append(stamps, int(f))
		}
	}
	ind := result["indicators"].(map[string]any)
	quoteArr := ind["quote"].([]any)
	quote := quoteArr[0].(map[string]any)
	series := func(key string) []*float64 {
		arr, _ := quote[key].([]any)
		out := make([]*float64, len(arr))
		for i, v := range arr {
			if f, ok := parseDouble(v); ok {
				out[i] = &f
			}
		}
		return out
	}
	closes := series("close")
	price, _ := parseDouble(meta["regularMarketPrice"])
	if price == 0 && len(closes) > 0 && closes[len(closes)-1] != nil {
		price = *closes[len(closes)-1]
	}
	prev, _ := parseDouble(meta["chartPreviousClose"])
	if prev <= 0 {
		prev, _ = parseDouble(meta["previousClose"])
	}
	regular, _ := meta["currentTradingPeriod"].(map[string]any)
	reg, _ := regular["regular"].(map[string]any)
	start := int(parseDoubleMust(reg["start"]))
	end := int(parseDoubleMust(reg["end"]))
	yc := yahooChart{
		price: price, prevClose: prev,
		dayHigh: parseDoubleMust(meta["regularMarketDayHigh"]), dayLow: parseDoubleMust(meta["regularMarketDayLow"]),
		volume: parseDoubleMust(meta["regularMarketVolume"]), gmtOffset: int(parseDoubleMust(meta["gmtoffset"])),
		regularStart: start, regularEnd: end, timestamps: stamps,
		opens: series("open"), highs: series("high"), lows: series("low"), closes: closes, volumes: series("volume"),
	}
	if t, ok := parseDouble(meta["regularMarketTime"]); ok {
		yc.marketTime = time.Unix(int64(t), 0)
		yc.hasMarketTime = true
	}
	return yc, nil
}

func parseYahooQuote(data []byte, sym Symbol) (Quote, error) {
	chart, err := parseYahooChart(data)
	if err != nil {
		return Quote{}, err
	}
	if chart.price <= 0 || chart.prevClose <= 0 {
		return Quote{}, &InvalidDataError{Reason: "雅虎行情为空"}
	}
	high, low := chart.dayHigh, chart.dayLow
	if high <= 0 {
		high = maxPtr(chart.highs, chart.price)
	}
	if low <= 0 {
		low = minPtr(chart.lows, chart.price)
	}
	open := chart.price
	if len(chart.opens) > 0 && chart.opens[0] != nil {
		open = *chart.opens[0]
	}
	high = math.Max(high, chart.price)
	low = math.Min(low, chart.price)
	name := sym.DisplayCode()
	if pr := futuresPreset(sym.Code); pr != nil {
		name = pr.name
	}
	isIndex := strings.HasPrefix(sym.Code, "100.")
	dec := inferSinaDecimals(chart.price)
	if isIndex {
		dec = 2
	}
	var qt time.Time
	if chart.hasMarketTime {
		qt = chart.marketTime
	}
	return Quote{
		Symbol: sym, Name: name, Price: chart.price, PrevClose: chart.prevClose, Open: open,
		High: high, Low: low, Volume: chart.volume, Source: ProviderYahoo, Time: qt, DecimalsHint: intPtr(dec),
	}, nil
}

func parseYahooMinute(data []byte, sym Symbol) (MinuteSeries, error) {
	chart, err := parseYahooChart(data)
	if err != nil {
		return MinuteSeries{}, err
	}
	if len(chart.timestamps) == 0 || chart.prevClose <= 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "雅虎分时为空"}
	}
	firstStamp := chart.timestamps[0]
	length := chart.regularEnd - chart.regularStart
	if length < 60 {
		length = 60
	}
	length /= 60
	dayShift := int(math.Floor(float64(firstStamp-chart.regularStart+3*3600) / 86400))
	sessionStart := chart.regularStart
	if chart.regularStart > 0 {
		sessionStart = chart.regularStart + dayShift*86400
	} else {
		sessionStart = firstStamp
	}
	if last := chart.timestamps[len(chart.timestamps)-1]; (last-sessionStart)/60 > length {
		length = (last - sessionStart) / 60
	}
	isIndex := strings.HasPrefix(sym.Code, "100.")
	offset := chart.gmtOffset
	if !isIndex {
		offset = 8 * 3600
	}
	localSeconds := sessionStart + offset
	startMinute := ((localSeconds % 86400) + 86400) % 86400 / 60
	axis := MinuteAxis{Segments: []Segment{{Start: startMinute, End: startMinute + length}}}
	var bars []MinuteBar
	for i, stamp := range chart.timestamps {
		if i >= len(chart.closes) || chart.closes[i] == nil || *chart.closes[i] <= 0 {
			continue
		}
		minute := startMinute + (stamp-sessionStart)/60
		idx, ok := axis.IndexForMinute(minute)
		if !ok {
			continue
		}
		vol := 0.0
		if i < len(chart.volumes) && chart.volumes[i] != nil {
			vol = *chart.volumes[i]
		}
		if len(bars) > 0 && bars[len(bars)-1].Index == idx {
			bars = bars[:len(bars)-1]
		}
		bars = append(bars, MinuteBar{Index: idx, Price: *chart.closes[i], Volume: vol})
	}
	if len(bars) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "雅虎分时为空"}
	}
	total := 0.0
	maxVol := 0.0
	for _, b := range bars {
		total += b.Volume
		if b.Volume > maxVol {
			maxVol = b.Volume
		}
	}
	if total <= 0 || (len(bars) >= 30 && maxVol > total*0.25) {
		for i := range bars {
			bars[i].Volume = 0
		}
	}
	loc := time.FixedZone("local", offset)
	t := time.Unix(int64(sessionStart), 0).In(loc)
	date := t.Format("20060102")
	dec := 2
	if !isIndex {
		dec = inferSinaDecimals(bars[0].Price)
	}
	return MinuteSeries{
		Symbol: sym, PrevClose: chart.prevClose, Date: date, Bars: bars, Source: ProviderYahoo,
		Axis: axis, DecimalsHint: intPtr(dec),
	}, nil
}

func maxPtr(arr []*float64, fallback float64) float64 {
	m := fallback
	for _, v := range arr {
		if v != nil && *v > m {
			m = *v
		}
	}
	return m
}

func minPtr(arr []*float64, fallback float64) float64 {
	m := fallback
	for _, v := range arr {
		if v != nil && *v < m {
			m = *v
		}
	}
	return m
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
