package data

import (
	"context"
	"testing"
)

const thsSample = `quotebridge_v6_realhead_hs_600519_last({"items":{"10":"1542.00","6":"1525.52","7":"1538.68","8":"1550.00","9":"1510.60","13":"4968462.00","19":"7631113400.00","name":"\u8d35\u5dde\u8305\u53f0","5":"600519","updateTime":"2026-12-11 15:30"}})`

type fixedHTTP struct{ body string }

func (f fixedHTTP) Get(context.Context, string, map[string]string) ([]byte, error) {
	return []byte(f.body), nil
}

func TestTHS解析实时行情(t *testing.T) {
	sym := mustSym(t, "sh600519")
	qs, err := NewThsProvider(fixedHTTP{thsSample}).FetchQuotes(context.Background(), []Symbol{sym})
	if err != nil || len(qs) != 1 {
		t.Fatal(err, qs)
	}
	q := qs[0]
	if q.Name != "贵州茅台" || q.Price != 1542 || q.PrevClose != 1525.52 || q.Volume != 49684.62 || q.Source != ProviderThs || q.Time.IsZero() {
		t.Fatalf("%+v", q)
	}
}

func TestTHS只服务沪深个股(t *testing.T) {
	p := NewThsProvider(nil)
	for code, want := range map[string]bool{"sh600519": true, "sz000001": true, "sh000001": false, "bj430047": false} {
		sym := mustSym(t, code)
		if got := p.CanServe(CapQuotes, &sym); got != want {
			t.Errorf("%s: 期望 %v", code, want)
		}
	}
	if p.CanServe(CapKLine, nil) {
		t.Error("K 线不应声明支持")
	}
}

func TestTHS异常响应(t *testing.T) {
	if _, err := NewThsProvider(fixedHTTP{`oops`}).FetchQuotes(context.Background(), []Symbol{mustSym(t, "sh600519")}); err == nil {
		t.Fatal("期望报错")
	}
}
