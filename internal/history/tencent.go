package history

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func tencentAdjustToken(qfq bool) string {
	if qfq {
		return "qfq"
	}
	return ""
}

func tencentKLineURL(sym data.Symbol, start, end string, count int, qfq bool) string {
	return fmt.Sprintf(
		"https://web.ifzq.gtimg.cn/appstock/app/fqkline/get?param=%s,day,%s,%s,%d,%s",
		sym.Full(), start, end, count, tencentAdjustToken(qfq),
	)
}

func tencentRecentURL(sym data.Symbol, count int, qfq bool) string {
	return fmt.Sprintf(
		"https://web.ifzq.gtimg.cn/appstock/app/fqkline/get?param=%s,day,,,%d,%s",
		sym.Full(), count, tencentAdjustToken(qfq),
	)
}

func parseTencentRows(body []byte, sym data.Symbol, qfq bool) ([]data.KLineBar, error) {
	var root map[string]any
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, &data.InvalidDataError{Reason: "腾讯K线结构"}
	}
	all, _ := root["data"].(map[string]any)
	node, _ := all[sym.Full()].(map[string]any)
	if node == nil {
		return nil, &data.InvalidDataError{Reason: "腾讯K线为空"}
	}
	key := "day"
	if qfq {
		key = "qfqday"
	}
	rows, _ := node[key].([]any)
	if rows == nil && qfq {
		rows, _ = node["qfqday"].([]any)
	}
	if rows == nil {
		rows, _ = node["day"].([]any)
	}
	isIndex := sym.Kind() == data.KindIndex
	var bars []data.KLineBar
	for _, row := range rows {
		r, _ := row.([]any)
		if len(r) < 5 {
			continue
		}
		date, _ := r[0].(string)
		o, ok1 := parseFloatAny(r[1])
		c, ok2 := parseFloatAny(r[2])
		h, ok3 := parseFloatAny(r[3])
		l, ok4 := parseFloatAny(r[4])
		if !ok1 || !ok2 || !ok3 || !ok4 || c <= 0 || h < l {
			continue
		}
		vol := 0.0
		if !isIndex && len(r) > 5 {
			if v, ok := parseFloatAny(r[5]); ok {
				vol = v
			}
		}
		bars = append(bars, data.KLineBar{Date: date, Open: o, Close: c, High: h, Low: l, Volume: vol})
	}
	if len(bars) == 0 {
		return nil, &data.InvalidDataError{Reason: "腾讯K线为空"}
	}
	return bars, nil
}

func parseFloatAny(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case string:
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

type tencentFetchOpts struct {
	minGap      time.Duration
	max501Retry int
}

func fetchTencentPage(ctx context.Context, http data.HTTPClient, sym data.Symbol, start, end string, qfq bool, opts tencentFetchOpts) ([]data.KLineBar, error) {
	url := tencentKLineURL(sym, start, end, tencentPageSize, qfq)
	var lastErr error
	retries := opts.max501Retry
	if retries <= 0 {
		retries = 4
	}
	for attempt := 0; attempt <= retries; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		body, err := http.Get(ctx, url, nil)
		if err != nil {
			if he, ok := err.(*data.HTTPStatusError); ok && he.Code == 501 {
				lastErr = err
				backoff(ctx, attempt, opts.minGap)
				continue
			}
			return nil, err
		}
		return parseTencentRows(body, sym, qfq)
	}
	return nil, lastErr
}

func backoff(ctx context.Context, attempt int, base time.Duration) {
	if base <= 0 {
		base = time.Second
	}
	d := base * time.Duration(1<<min(attempt, 4))
	t := time.NewTimer(d)
	select {
	case <-ctx.Done():
		t.Stop()
	case <-t.C:
	}
}

func fetchTencentBackfill(ctx context.Context, http data.HTTPClient, sym data.Symbol, now time.Time, opts tencentFetchOpts, onProgress func(done, total float64)) (*dayStore, bool, error) {
	end := chinatime.DayString(now)
	start := ""
	partial := false
	var all []data.KLineBar
	pages := 0
	for {
		if err := ctx.Err(); err != nil {
			return barsToStore(all, data.ProviderTencent), partial, err
		}
		if opts.minGap > 0 && pages > 0 {
			timer := time.NewTimer(opts.minGap)
			select {
			case <-ctx.Done():
				timer.Stop()
				return barsToStore(all, data.ProviderTencent), partial, ctx.Err()
			case <-timer.C:
			}
		}
		bars, err := fetchTencentPage(ctx, http, sym, start, end, false, opts)
		if err != nil {
			if len(all) > 0 {
				partial = true
				return barsToStore(all, data.ProviderTencent), partial, err
			}
			return nil, false, err
		}
		if len(bars) == 0 {
			break
		}
		// 腾讯返回升序
		all = prependUniqueBars(all, bars)
		pages++
		if onProgress != nil {
			onProgress(float64(pages), float64(pages+8))
		}
		if len(bars) < tencentPageSize {
			break
		}
		earliest := bars[0].Date
		t, err := time.Parse("2006-01-02", earliest)
		if err != nil {
			break
		}
		end = t.AddDate(0, 0, -1).Format("2006-01-02")
	}
	store := barsToStore(all, data.ProviderTencent)
	if len(store.Dates) == 0 {
		return nil, partial, &data.InvalidDataError{Reason: "腾讯回填为空"}
	}
	// 前复权因子:再拉一遍 qfq 全序列对齐日期
	qfqBars, err := fetchTencentQFQAligned(ctx, http, sym, store.Dates[0], store.Dates[len(store.Dates)-1], opts)
	if err != nil && len(all) > 0 {
		partial = true
	} else {
		applyBarFactors(store, qfqBars)
	}
	return store, partial, nil
}

func fetchTencentQFQAligned(ctx context.Context, http data.HTTPClient, sym data.Symbol, from, to string, opts tencentFetchOpts) ([]data.KLineBar, error) {
	// 简化:分页拉 qfq 与 none 同区间
	var qfqAll []data.KLineBar
	end := to
	for {
		bars, err := fetchTencentPage(ctx, http, sym, from, end, true, opts)
		if err != nil {
			return qfqAll, err
		}
		if len(bars) == 0 {
			break
		}
		qfqAll = prependUniqueBars(qfqAll, bars)
		if len(bars) < tencentPageSize {
			break
		}
		t, _ := time.Parse("2006-01-02", bars[0].Date)
		end = t.AddDate(0, 0, -1).Format("2006-01-02")
		if t.Format("2006-01-02") <= from {
			break
		}
		if opts.minGap > 0 {
			timer := time.NewTimer(opts.minGap)
			select {
			case <-ctx.Done():
				timer.Stop()
				return qfqAll, ctx.Err()
			case <-timer.C:
			}
		}
	}
	return qfqAll, nil
}

func prependUniqueBars(existing, page []data.KLineBar) []data.KLineBar {
	merged := MergeBars(page, existing)
	return merged
}

func barsToStore(bars []data.KLineBar, src data.ProviderID) *dayStore {
	st := &dayStore{Source: src}
	for _, b := range bars {
		st.Dates = append(st.Dates, b.Date)
		st.Open = append(st.Open, b.Open)
		st.High = append(st.High, b.High)
		st.Low = append(st.Low, b.Low)
		st.Close = append(st.Close, b.Close)
		st.Volume = append(st.Volume, b.Volume)
		st.Factor = append(st.Factor, 1)
	}
	return st
}

func applyBarFactors(raw *dayStore, qfq []data.KLineBar) {
	m := make(map[string]float64, len(qfq))
	for _, b := range qfq {
		m[b.Date] = b.Close
	}
	for i, d := range raw.Dates {
		qc, ok := m[d]
		if !ok || raw.Close[i] <= 0 {
			if raw.Factor[i] == 0 {
				raw.Factor[i] = 1
			}
			continue
		}
		raw.Factor[i] = qc / raw.Close[i]
	}
}

func fetchTencentIncremental(ctx context.Context, http data.HTTPClient, sym data.Symbol, n int) (none, qfq []data.KLineBar, err error) {
	uNone := tencentRecentURL(sym, n, false)
	uQfq := tencentRecentURL(sym, n, true)
	b0, err := http.Get(ctx, uNone, nil)
	if err != nil {
		return nil, nil, err
	}
	none, err = parseTencentRows(b0, sym, false)
	if err != nil {
		return nil, nil, err
	}
	b1, err := http.Get(ctx, uQfq, nil)
	if err != nil {
		return none, nil, err
	}
	qfq, err = parseTencentRows(b1, sym, true)
	return none, qfq, err
}

// factorMismatch 重叠区间内因子相对差是否超过阈值。
func factorMismatch(raw *dayStore, none, qfq []data.KLineBar) bool {
	qm := make(map[string]float64, len(qfq))
	for _, b := range qfq {
		qm[b.Date] = b.Close
	}
	nm := make(map[string]float64, len(none))
	for _, b := range none {
		nm[b.Date] = b.Close
	}
	const eps = 1e-4
	for _, d := range raw.Dates {
		nc, ok1 := nm[d]
		qc, ok2 := qm[d]
		if !ok1 || !ok2 || nc <= 0 {
			continue
		}
		want := qc / nc
		i := raw.indexOf(d)
		if i < 0 {
			continue
		}
		got := raw.Factor[i]
		if got == 0 {
			got = 1
		}
		rel := (got - want) / want
		if rel < 0 {
			rel = -rel
		}
		if rel > eps {
			return true
		}
	}
	return false
}

type ctxNowKey struct{}

func withNow(ctx context.Context, now func() time.Time) context.Context {
	return context.WithValue(ctx, ctxNowKey{}, now)
}

func optsNow(ctx context.Context) time.Time {
	if f, ok := ctx.Value(ctxNowKey{}).(func() time.Time); ok && f != nil {
		return f()
	}
	return chinatime.In(time.Now())
}

// mergeIncremental 合并不复权日线与因子。
func mergeIncremental(raw *dayStore, none, qfq []data.KLineBar) {
	qm := make(map[string]float64, len(qfq))
	for _, b := range qfq {
		qm[b.Date] = b.Close
	}
	for _, b := range none {
		f := 1.0
		if qc, ok := qm[b.Date]; ok && b.Close > 0 {
			f = qc / b.Close
		}
		raw.upsertBar(b, f)
	}
}

func (d *dayStore) indexOf(date string) int {
	for i, x := range d.Dates {
		if x == date {
			return i
		}
	}
	return -1
}

func (d *dayStore) upsertBar(b data.KLineBar, factor float64) {
	if i := d.indexOf(b.Date); i >= 0 {
		d.Open[i], d.High[i], d.Low[i], d.Close[i] = b.Open, b.High, b.Low, b.Close
		d.Volume[i] = b.Volume
		d.Factor[i] = factor
		return
	}
	// 追加在末尾或插入保持有序
	if len(d.Dates) == 0 || b.Date > d.Dates[len(d.Dates)-1] {
		d.Dates = append(d.Dates, b.Date)
		d.Open = append(d.Open, b.Open)
		d.High = append(d.High, b.High)
		d.Low = append(d.Low, b.Low)
		d.Close = append(d.Close, b.Close)
		d.Volume = append(d.Volume, b.Volume)
		d.Factor = append(d.Factor, factor)
		return
	}
	merged := barsToStore(MergeBars(d.toBars(), []data.KLineBar{b}), d.Source)
	*d = *merged
	for i := range d.Factor {
		if d.Dates[i] == b.Date {
			d.Factor[i] = factor
		}
	}
}

func (d *dayStore) toBars() []data.KLineBar {
	n := len(d.Dates)
	out := make([]data.KLineBar, n)
	for i := 0; i < n; i++ {
		out[i] = data.KLineBar{
			Date: d.Dates[i], Open: d.Open[i], High: d.High[i], Low: d.Low[i],
			Close: d.Close[i], Volume: d.Volume[i],
		}
	}
	return out
}
