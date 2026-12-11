package data

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

func fixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(file), "testdata")
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func fixtureText(t *testing.T, name string) string {
	return string(fixtureBytes(t, name))
}

func mustSym(t *testing.T, full string) Symbol {
	t.Helper()
	s, ok := ParseSymbol(full)
	if !ok {
		t.Fatalf("非法代码 %s", full)
	}
	return s
}

type callLog struct {
	mu    sync.Mutex
	calls []ProviderID
}

func (c *callLog) add(id ProviderID) {
	c.mu.Lock()
	c.calls = append(c.calls, id)
	c.mu.Unlock()
}

func (c *callLog) count(id ProviderID) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, x := range c.calls {
		if x == id {
			n++
		}
	}
	return n
}

func makeTestQuote(t *testing.T, full string, price, prev float64, src ProviderID) Quote {
	s := mustSym(t, full)
	return Quote{
		Symbol: s, Name: "测试", Price: price, PrevClose: prev, Open: prev,
		High: price, Low: prev, Volume: 100, Amount: 1000, Turnover: floatPtr(1),
		Source: src,
	}
}

// mockProvider 可编排行为的模拟数据源。
type mockProvider struct {
	id     ProviderID
	caps   map[Capability]bool
	log    *callLog
	quotes func() ([]Quote, error)
	search func(string) ([]SearchResult, error)
	minute func(Symbol) (MinuteSeries, error)
}

func (m *mockProvider) ID() ProviderID { return m.id }

func (m *mockProvider) Capabilities() map[Capability]bool {
	if m.caps != nil {
		return m.caps
	}
	return map[Capability]bool{CapQuotes: true, CapMinute: true, CapSearch: true, CapFuturesQuotes: true, CapFuturesMinute: true}
}

func (m *mockProvider) CanServe(c Capability, sym *Symbol) bool {
	if sym != nil && sym.IsFuture() {
		return m.Capabilities()[c]
	}
	return m.Capabilities()[c]
}

func (m *mockProvider) FetchQuotes(context.Context, []Symbol) ([]Quote, error) {
	if m.log != nil {
		m.log.add(m.id)
	}
	if m.quotes != nil {
		return m.quotes()
	}
	return nil, errMock
}

func (m *mockProvider) FetchMinute(_ context.Context, sym Symbol) (MinuteSeries, error) {
	if m.log != nil {
		m.log.add(m.id)
	}
	if m.minute != nil {
		return m.minute(sym)
	}
	return MinuteSeries{}, errMock
}

func (m *mockProvider) FetchKLine(context.Context, Symbol, KLinePeriod) (KLineSeries, error) {
	return KLineSeries{}, ErrUnsupported
}

func (m *mockProvider) Search(_ context.Context, keyword string) ([]SearchResult, error) {
	if m.log != nil {
		m.log.add(m.id)
	}
	if m.search != nil {
		return m.search(keyword)
	}
	if m.quotes != nil {
		q, err := m.quotes()
		if err != nil {
			return nil, err
		}
		var out []SearchResult
		for _, x := range q {
			out = append(out, SearchResult{Symbol: x.Symbol, Name: x.Name})
		}
		return out, nil
	}
	return nil, errMock
}

func (m *mockProvider) SearchFutures(context.Context, string) ([]SearchResult, error) {
	return nil, ErrUnsupported
}

var errMock = &InvalidDataError{Reason: "模拟失败"}
