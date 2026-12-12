package data

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/coder/websocket"
)

// TradingViewProvider TradingView 数据源(现货黄金等)。
type TradingViewProvider struct {
	http HTTPClient
}

// NewTradingViewProvider 构造 TradingView 数据源。
func NewTradingViewProvider(http HTTPClient) *TradingViewProvider {
	return &TradingViewProvider{http: http}
}

func (p *TradingViewProvider) ID() ProviderID { return ProviderTradingView }

func (p *TradingViewProvider) Capabilities() map[Capability]bool {
	return map[Capability]bool{CapFuturesQuotes: true, CapFuturesMinute: true, CapKLine: true}
}

func (p *TradingViewProvider) CanServe(c Capability, sym *Symbol) bool {
	if !p.Capabilities()[c] {
		return false
	}
	if sym == nil {
		return true
	}
	return sym.IsFuture() && futuresTradingViewCode(sym.Code) != ""
}

func (p *TradingViewProvider) FetchQuotes(ctx context.Context, symbols []Symbol) ([]Quote, error) {
	var out []Quote
	for _, sym := range symbols {
		if !p.CanServe(CapFuturesQuotes, &sym) {
			continue
		}
		q, err := p.fetchQuote(ctx, sym)
		if err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, nil
}

func (p *TradingViewProvider) fetchQuote(ctx context.Context, sym Symbol) (Quote, error) {
	code := futuresTradingViewCode(sym.Code)
	url := "https://scanner.tradingview.com/symbol?symbol=" + encodeQuery(code) + "&fields=close,open,high,low,change_abs,volume&no_404=true"
	data, err := p.http.Get(ctx, url, tradingViewOrigin)
	if err != nil {
		return Quote{}, err
	}
	return parseTradingViewQuote(data, sym)
}

func (p *TradingViewProvider) FetchMinute(ctx context.Context, sym Symbol) (MinuteSeries, error) {
	code := futuresTradingViewCode(sym.Code)
	if code == "" {
		return MinuteSeries{}, ErrUnsupported
	}
	q, err := p.fetchQuote(ctx, sym)
	if err != nil {
		return MinuteSeries{}, err
	}
	raw, err := fetchTradingViewBars(ctx, code, "1", 1500)
	if err != nil {
		return MinuteSeries{}, err
	}
	bars, err := parseTradingViewBars(raw)
	if err != nil {
		return MinuteSeries{}, err
	}
	return parseTradingViewMinute(bars, sym, q.PrevClose)
}

func (p *TradingViewProvider) FetchKLine(ctx context.Context, sym Symbol, period KLinePeriod) (KLineSeries, error) {
	if period.IsMinute() {
		return KLineSeries{}, ErrUnsupported
	}
	code := futuresTradingViewCode(sym.Code)
	if code == "" {
		return KLineSeries{}, ErrUnsupported
	}
	tf := "1D"
	switch period {
	case PeriodWeek:
		tf = "1W"
	case PeriodMonth:
		tf = "1M"
	}
	raw, err := fetchTradingViewBars(ctx, code, tf, KLineFetchCount)
	if err != nil {
		return KLineSeries{}, err
	}
	bars, err := parseTradingViewBars(raw)
	if err != nil {
		return KLineSeries{}, err
	}
	return parseTradingViewKLine(bars, sym, period)
}

func (p *TradingViewProvider) Search(context.Context, string) ([]SearchResult, error) {
	return nil, ErrUnsupported
}
func (p *TradingViewProvider) SearchFutures(context.Context, string) ([]SearchResult, error) {
	return nil, ErrUnsupported
}

func tvFrame(method string, params []any) string {
	body, _ := json.Marshal(map[string]any{"m": method, "p": params})
	return fmt.Sprintf("~m~%d~m~%s", len(body), body)
}

func fetchTradingViewBars(ctx context.Context, code, timeframe string, count int) (string, error) {
	dialCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(dialCtx, "wss://data.tradingview.com/socket.io/websocket", &websocket.DialOptions{
		HTTPHeader: map[string][]string{"Origin": {"https://cn.tradingview.com"}},
	})
	if err != nil {
		return "", err
	}
	defer conn.Close(websocket.StatusGoingAway, "")

	readCtx, readCancel := context.WithCancel(ctx)
	defer readCancel()

	chart := "cs_" + randomTVSessionID(12)
	symbolJSON := fmt.Sprintf(`={"symbol":"%s","adjustment":"splits"}`, code)
	handshake := []string{
		tvFrame("set_auth_token", []any{"unauthorized_user_token"}),
		tvFrame("chart_create_session", []any{chart, ""}),
		tvFrame("resolve_symbol", []any{chart, "sds_sym_1", symbolJSON}),
		tvFrame("create_series", []any{chart, "sds_1", "s1", "sds_sym_1", timeframe, count, ""}),
	}
	resultCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		defer close(resultCh)
		for _, msg := range handshake {
			if err := conn.Write(readCtx, websocket.MessageText, []byte(msg)); err != nil {
				errCh <- err
				return
			}
		}
		var buffer strings.Builder
		for {
			_, data, err := conn.Read(readCtx)
			if err != nil {
				errCh <- err
				return
			}
			text := string(data)
			for _, part := range tradingViewFrames(text) {
				if strings.HasPrefix(part, "~h~") {
					_ = conn.Write(readCtx, websocket.MessageText, []byte(fmt.Sprintf("~m~%d~m~%s", len(part), part)))
				}
				if strings.Contains(part, `"symbol_error"`) || strings.Contains(part, `"critical_error"`) || strings.Contains(part, `"series_error"`) {
					errCh <- &InvalidDataError{Reason: "TradingView 报错"}
					return
				}
			}
			buffer.WriteString(text)
			if strings.Contains(text, "series_completed") {
				resultCh <- buffer.String()
				return
			}
		}
	}()

	timeout := time.NewTimer(10 * time.Second)
	defer timeout.Stop()
	select {
	case <-ctx.Done():
		readCancel()
		return "", ctx.Err()
	case <-timeout.C:
		readCancel()
		return "", &InvalidDataError{Reason: "TradingView 超时"}
	case err := <-errCh:
		return "", err
	case s := <-resultCh:
		if s == "" {
			return "", ErrEmptyResponse
		}
		return s, nil
	}
}

func randomTVSessionID(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz"
	b := make([]byte, n)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = letters[int(b[i])%len(letters)]
	}
	return string(b)
}

func tradingViewFrames(raw string) []string {
	var parts []string
	remaining := raw
	for {
		idx := strings.Index(remaining, "~m~")
		if idx < 0 {
			break
		}
		remaining = remaining[idx+3:]
		end := strings.Index(remaining, "~m~")
		if end < 0 {
			break
		}
		lenStr := remaining[:end]
		remaining = remaining[end+3:]
		var length int
		fmt.Sscanf(lenStr, "%d", &length)
		if length <= 0 || length > len(remaining) {
			break
		}
		parts = append(parts, remaining[:length])
		remaining = remaining[length:]
	}
	return parts
}

type tvRawBar struct {
	time                   float64
	open, high, low, close float64
	volume                 float64
}

func parseTradingViewBars(raw string) ([]tvRawBar, error) {
	byIndex := map[int]tvRawBar{}
	for _, part := range tradingViewFrames(raw) {
		if !strings.HasPrefix(part, "{") {
			continue
		}
		var root map[string]any
		if json.Unmarshal([]byte(part), &root) != nil {
			continue
		}
		m, _ := root["m"].(string)
		if m != "timescale_update" && m != "du" {
			continue
		}
		p, _ := root["p"].([]any)
		if len(p) < 2 {
			continue
		}
		p1, _ := p[1].(map[string]any)
		series, _ := p1["sds_1"].(map[string]any)
		rows, _ := series["s"].([]any)
		for _, rowAny := range rows {
			row, _ := rowAny.(map[string]any)
			idxF, _ := parseDouble(row["i"])
			idx := int(idxF)
			v, _ := row["v"].([]any)
			if len(v) < 5 {
				continue
			}
			t, ok0 := parseDouble(v[0])
			o, ok1 := parseDouble(v[1])
			h, ok2 := parseDouble(v[2])
			l, ok3 := parseDouble(v[3])
			c, ok4 := parseDouble(v[4])
			if !ok0 || !ok1 || !ok2 || !ok3 || !ok4 {
				continue
			}
			vol := 0.0
			if len(v) > 5 {
				vol, _ = parseDouble(v[5])
			}
			byIndex[idx] = tvRawBar{time: t, open: o, high: h, low: l, close: c, volume: vol}
		}
	}
	if len(byIndex) == 0 {
		return nil, &InvalidDataError{Reason: "TradingView 无K线"}
	}
	sorted := make([]tvRawBar, 0, len(byIndex))
	for _, idx := range sortedTVKeys(byIndex) {
		sorted = append(sorted, byIndex[idx])
	}
	return sorted, nil
}

func sortedTVKeys(m map[int]tvRawBar) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j-1] > keys[j]; j-- {
			keys[j-1], keys[j] = keys[j], keys[j-1]
		}
	}
	return keys
}

func parseTradingViewQuote(data []byte, sym Symbol) (Quote, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return Quote{}, &InvalidDataError{Reason: "TradingView 行情结构"}
	}
	price, ok := parseDouble(root["close"])
	if !ok || price <= 0 {
		return Quote{}, &InvalidDataError{Reason: "TradingView 行情结构"}
	}
	change, ok := parseDouble(root["change_abs"])
	if !ok {
		return Quote{}, &InvalidDataError{Reason: "TradingView 行情结构"}
	}
	prev := price - change
	open := parseDoubleMust(root["open"])
	if open == 0 {
		open = price
	}
	high := parseDoubleMust(root["high"])
	low := parseDoubleMust(root["low"])
	name := sym.DisplayCode()
	if pr := futuresPreset(sym.Code); pr != nil {
		name = pr.name
	}
	return Quote{
		Symbol: sym, Name: name, Price: price, PrevClose: prev, Open: open,
		High: math.Max(high, price), Low: math.Min(low, price),
		Volume: parseDoubleMust(root["volume"]), Source: ProviderTradingView, Time: time.Now(),
		DecimalsHint: intPtr(2),
	}, nil
}

func parseTradingViewKLine(raw []tvRawBar, sym Symbol, period KLinePeriod) (KLineSeries, error) {
	if len(raw) > KLineFetchCount {
		raw = raw[len(raw)-KLineFetchCount:]
	}
	loc, _ := time.LoadLocation("America/New_York")
	if loc == nil {
		loc = time.FixedZone("NY", -5*3600)
	}
	var bars []KLineBar
	for _, r := range raw {
		t := time.Unix(int64(r.time)+8*3600, 0).In(loc)
		date := fmt.Sprintf("%04d-%02d-%02d", t.Year(), t.Month(), t.Day())
		bars = append(bars, KLineBar{
			Date: date, Open: r.open, Close: r.close, High: r.high, Low: r.low, Volume: r.volume,
		})
	}
	return KLineSeries{Symbol: sym, Period: period, Bars: bars, Source: ProviderTradingView, Decimals: 2}, nil
}

func parseTradingViewMinute(raw []tvRawBar, sym Symbol, prevClose float64) (MinuteSeries, error) {
	if len(raw) == 0 || prevClose <= 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "TradingView 分时为空"}
	}
	last := raw[len(raw)-1]
	loc, _ := time.LoadLocation("America/New_York")
	if loc == nil {
		loc = time.FixedZone("NY", -5*3600)
	}
	lastDate := time.Unix(int64(last.time), 0).In(loc)
	open := time.Date(lastDate.Year(), lastDate.Month(), lastDate.Day(), 17, 0, 0, 0, loc)
	if open.After(lastDate) {
		open = open.Add(-24 * time.Hour)
	}
	sessionStart := int(open.Unix())
	local := sessionStart + 8*3600
	startMinute := ((local % 86400) + 86400) % 86400 / 60
	axis := MinuteAxis{Segments: []Segment{{Start: startMinute, End: startMinute + 1440}}}
	var bars []MinuteBar
	for _, r := range raw {
		if int(r.time) < sessionStart {
			continue
		}
		idx, ok := axis.IndexForMinute(startMinute + (int(r.time)-sessionStart)/60)
		if !ok {
			continue
		}
		if len(bars) > 0 && bars[len(bars)-1].Index == idx {
			bars = bars[:len(bars)-1]
		}
		bars = append(bars, MinuteBar{Index: idx, Price: r.close, Volume: r.volume})
	}
	if len(bars) == 0 {
		return MinuteSeries{}, &InvalidDataError{Reason: "TradingView 分时为空"}
	}
	tradeOpen := open.Add(8 * time.Hour)
	date := tradeOpen.Format("20060102")
	return MinuteSeries{
		Symbol: sym, PrevClose: prevClose, Date: date, Bars: bars, Source: ProviderTradingView,
		Axis: axis, DecimalsHint: intPtr(2),
	}, nil
}
