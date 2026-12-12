package history

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func tencentJSON(sym data.Symbol, key string, rows [][]any) []byte {
	var b strings.Builder
	b.WriteString(`{"data":{"`)
	b.WriteString(sym.Full())
	b.WriteString(`":{"`)
	b.WriteString(key)
	b.WriteString(`":[`)
	for i, r := range rows {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("[")
		for j, v := range r {
			if j > 0 {
				b.WriteString(",")
			}
			switch x := v.(type) {
			case string:
				b.WriteString(`"` + x + `"`)
			default:
				b.WriteString(fmt.Sprint(x))
			}
		}
		b.WriteString("]")
	}
	b.WriteString("]}}}")
	return []byte(b.String())
}

func TestTencentPaginationAnd501(t *testing.T) {
	sym := mustSym(t, "sh600519")
	var page atomic.Int32
	h := &mockHTTP{fn: func(url string) ([]byte, error) {
		p := page.Add(1)
		if p == 2 {
			return nil, &data.HTTPStatusError{Code: 501}
		}
		if strings.Contains(url, "2025-01-05") {
			return tencentJSON(sym, "day", [][]any{
				{"2025-01-02", 1, 2, 3, 0.5, 100},
			}), nil
		}
		if strings.Contains(url, "qfq") {
			return tencentJSON(sym, "qfqday", [][]any{
				{"2025-01-10", 2, 4, 5, 1, 100},
				{"2025-01-09", 2, 3, 4, 1, 100},
			}), nil
		}
		return tencentJSON(sym, "day", [][]any{
			{"2025-01-10", 1, 2, 3, 0.5, 100},
			{"2025-01-09", 1, 1.5, 2, 0.5, 100},
		}), nil
	}}
	store, partial, err := fetchTencentBackfill(context.Background(), h, sym, time.Date(2025, 1, 11, 10, 0, 0, 0, time.UTC), tencentFetchOpts{minGap: 0}, nil)
	if store == nil || len(store.Dates) == 0 {
		t.Fatal(err)
	}
	if !partial && err != nil {
		t.Fatal(err)
	}
}

func TestIncrementalAndFactorMismatch(t *testing.T) {
	raw := &dayStore{
		Dates: []string{"2025-01-08"}, Open: []float64{10}, High: []float64{11}, Low: []float64{9},
		Close: []float64{10}, Volume: []float64{1}, Factor: []float64{1.1},
	}
	none := []data.KLineBar{{Date: "2025-01-08", Close: 10, Open: 10, High: 10, Low: 10}}
	qfq := []data.KLineBar{{Date: "2025-01-08", Close: 12, Open: 12, High: 12, Low: 12}}
	if !factorMismatch(raw, none, qfq) {
		t.Fatal("应触发因子不一致")
	}
	qfq[0].Close = 11
	if factorMismatch(raw, none, qfq) {
		t.Fatal("微小差异不应触发")
	}
	mergeIncremental(raw, []data.KLineBar{
		{Date: "2025-01-09", Open: 1, Close: 2, High: 3, Low: 1, Volume: 5},
	}, []data.KLineBar{
		{Date: "2025-01-09", Open: 2, Close: 4, High: 6, Low: 2, Volume: 5},
	})
	if raw.Dates[len(raw.Dates)-1] != "2025-01-09" || raw.Factor[1] != 2 {
		t.Fatalf("%+v %+v", raw.Dates, raw.Factor)
	}
}
