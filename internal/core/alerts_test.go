package core

import (
	"path/filepath"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func quoteOf(full string, price, prev float64) func(string) (data.Quote, bool) {
	sym, _ := data.ParseSymbol(full)
	return func(f string) (data.Quote, bool) {
		if f != full {
			return data.Quote{}, false
		}
		return data.Quote{Symbol: sym, Price: price, PrevClose: prev}, true
	}
}

func TestAlertAddValidation(t *testing.T) {
	s, _ := NewAlertStore("")
	if _, ok := s.Add("sh600519", AlertPriceGE, 0, AlertOnce); ok {
		t.Fatal("价格必须 > 0")
	}
	if _, ok := s.Add("", AlertPriceGE, 10, AlertOnce); ok {
		t.Fatal("标的不能为空")
	}
	r, ok := s.Add("sh600519", AlertPctLE, 3, AlertDaily)
	if !ok || r.Value != -3 {
		t.Fatalf("跌幅阈值应归一为负数: %+v", r)
	}
	r2, _ := s.Add("sh600519", AlertPctGE, -4, "weird")
	if r2.Value != 4 || r2.Repeat != AlertOnce {
		t.Fatalf("涨幅阈值取正、未知重复方式回落仅一次: %+v", r2)
	}
}

func TestAlertEvaluateOnce(t *testing.T) {
	s, _ := NewAlertStore("")
	s.Add("sh600519", AlertPriceGE, 1600, AlertOnce)
	now := cn(2026, 12, 11, 10, 0, 0)
	if got := s.Evaluate(now, quoteOf("sh600519", 1590, 1500)); len(got) != 0 {
		t.Fatal("未达阈值不应触发")
	}
	got := s.Evaluate(now, quoteOf("sh600519", 1601, 1500))
	if len(got) != 1 || got[0].Price != 1601 {
		t.Fatalf("应触发一次: %+v", got)
	}
	if got := s.Evaluate(now, quoteOf("sh600519", 1700, 1500)); len(got) != 0 {
		t.Fatal("仅一次:触发后应自动关闭")
	}
	if s.Rules()[0].On {
		t.Fatal("触发后规则应被关闭")
	}
}

func TestAlertEvaluateDaily(t *testing.T) {
	s, _ := NewAlertStore("")
	s.Add("sh000001", AlertPctLE, 2, AlertDaily) // 日跌幅 ≤ -2%
	d1 := cn(2026, 12, 11, 10, 0, 0)
	if got := s.Evaluate(d1, quoteOf("sh000001", 3000, 3100)); len(got) != 1 { // -3.2%
		t.Fatalf("应触发: %v", got)
	}
	if got := s.Evaluate(d1.Add(60e9), quoteOf("sh000001", 2990, 3100)); len(got) != 0 {
		t.Fatal("同一天不重复提醒")
	}
	d2 := cn(2026, 12, 14, 10, 0, 0)
	if got := s.Evaluate(d2, quoteOf("sh000001", 2990, 3100)); len(got) != 1 {
		t.Fatal("次日应再次提醒")
	}
	if !s.Rules()[0].On {
		t.Fatal("每日提醒不应被自动关闭")
	}
}

func TestAlertInvalidQuoteAndPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alerts.json")
	s, _ := NewAlertStore(path)
	r, _ := s.Add("sh600519", AlertPriceLE, 1400, AlertOnce)
	// 无行情 / 价格为 0 不触发。
	if got := s.Evaluate(cn(2026, 12, 11, 10, 0, 0), quoteOf("sz000001", 1, 1)); len(got) != 0 {
		t.Fatal("无行情不触发")
	}
	if got := s.Evaluate(cn(2026, 12, 11, 10, 0, 0), quoteOf("sh600519", 0, 1500)); len(got) != 0 {
		t.Fatal("价格 0 不触发")
	}
	s2, _ := NewAlertStore(path)
	if rules := s2.Rules(); len(rules) != 1 || rules[0].ID != r.ID {
		t.Fatalf("应持久化并可重新读取: %+v", rules)
	}
	s2.SetOn(r.ID, false)
	s2.SetOn(r.ID, true)
	if !s2.HasActive("sh600519") {
		t.Fatal("重新开启后应有效")
	}
	s2.RemoveSymbol("sh600519")
	if len(s2.Rules()) != 0 {
		t.Fatal("删除标的应清理规则")
	}
}

func TestAlertDescribe(t *testing.T) {
	if got := (AlertRule{Kind: AlertPriceGE, Value: 1600}).Describe(); got != "价格 ≥ 1600" {
		t.Fatalf("描述: %q", got)
	}
	if got := (AlertRule{Kind: AlertPctLE, Value: -2.5}).Describe(); got != "日跌幅 ≤ -2.5%" {
		t.Fatalf("描述: %q", got)
	}
}
