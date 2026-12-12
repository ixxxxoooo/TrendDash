package history

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func fixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(file), "testdata")
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func mustSym(t *testing.T, full string) data.Symbol {
	t.Helper()
	s, ok := data.ParseSymbol(full)
	if !ok {
		t.Fatalf("非法代码 %s", full)
	}
	return s
}

type mockHTTP struct {
	mu    sync.Mutex
	calls []string
	fn    func(url string) ([]byte, error)
}

func (m *mockHTTP) Get(ctx context.Context, url string, headers map[string]string) ([]byte, error) {
	_ = ctx
	_ = headers
	m.mu.Lock()
	m.calls = append(m.calls, url)
	m.mu.Unlock()
	if m.fn != nil {
		return m.fn(url)
	}
	return nil, data.ErrEmptyResponse
}

func (m *mockHTTP) callCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.calls)
}

func tempService(t *testing.T, http data.HTTPClient, now func() time.Time) *Service {
	t.Helper()
	dir := t.TempDir()
	s := NewService(Options{Dir: dir, HTTP: http, Now: now, MinGap: 0, RefreshAge: 0})
	return s
}
