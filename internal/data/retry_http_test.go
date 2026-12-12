package data

import (
	"context"
	"errors"
	"testing"
	"time"
)

type seqHTTP struct {
	errs  []error
	calls int
}

func (h *seqHTTP) Get(context.Context, string, map[string]string) ([]byte, error) {
	i := h.calls
	h.calls++
	if i < len(h.errs) && h.errs[i] != nil {
		return nil, h.errs[i]
	}
	return []byte("ok"), nil
}

func fastRetry(in HTTPClient) *RetryHTTPClient {
	return &RetryHTTPClient{Inner: in, Attempts: 3, Backoff: time.Millisecond}
}

func TestRetry网络错误后成功(t *testing.T) {
	in := &seqHTTP{errs: []error{errors.New("connection reset"), &HTTPStatusError{Code: 503}}}
	b, err := fastRetry(in).Get(context.Background(), "x", nil)
	if err != nil || string(b) != "ok" || in.calls != 3 {
		t.Fatal(err, string(b), in.calls)
	}
}

func TestRetry4xx不重试(t *testing.T) {
	in := &seqHTTP{errs: []error{&HTTPStatusError{Code: 404}}}
	if _, err := fastRetry(in).Get(context.Background(), "x", nil); err == nil || in.calls != 1 {
		t.Fatal(err, in.calls)
	}
}

func TestRetry空响应与429会重试(t *testing.T) {
	in := &seqHTTP{errs: []error{ErrEmptyResponse, &HTTPStatusError{Code: 429}}}
	if _, err := fastRetry(in).Get(context.Background(), "x", nil); err != nil || in.calls != 3 {
		t.Fatal(err, in.calls)
	}
}

func TestRetry次数耗尽返回最后错误(t *testing.T) {
	e := errors.New("down")
	in := &seqHTTP{errs: []error{e, e, e, e}}
	if _, err := fastRetry(in).Get(context.Background(), "x", nil); !errors.Is(err, e) || in.calls != 3 {
		t.Fatal(err, in.calls)
	}
}

func TestRetry取消后不再重试(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	in := &seqHTTP{errs: []error{errors.New("x"), errors.New("x")}}
	if _, err := fastRetry(in).Get(ctx, "x", nil); err == nil || in.calls != 1 {
		t.Fatal(err, in.calls)
	}
}

type fooProvider struct{ UnsupportedProvider }

func (fooProvider) ID() ProviderID                    { return "foo" }
func (fooProvider) Capabilities() map[Capability]bool { return map[Capability]bool{} }
func (fooProvider) CanServe(Capability, *Symbol) bool { return false }

func TestRegistry新增数据源只需适配器(t *testing.T) {
	RegisterProvider("foo", 5, func(HTTPClient) Provider { return fooProvider{} })
	defer func() { // 还原,避免影响其它测试
		registryMu.Lock()
		defer registryMu.Unlock()
		for i, r := range registry {
			if r.id == "foo" {
				registry = append(registry[:i], registry[i+1:]...)
				break
			}
		}
	}()
	ids := RegisteredProviders()
	if len(ids) < 5 || ids[0] != "foo" || ids[1] != ProviderTencent {
		t.Fatal(ids)
	}
	ps := BuildProviders(nil)
	if ps[0].ID() != "foo" {
		t.Fatal(ps[0].ID())
	}
	if _, err := ps[0].FetchQuotes(context.Background(), nil); !errors.Is(err, ErrUnsupported) {
		t.Fatal(err)
	}
}
