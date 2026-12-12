package news

import "testing"

func TestMatcherCodeBoundary(t *testing.T) {
	m := NewMatcher([]Target{{Full: "sh600519", Name: "贵州茅台"}})
	got := m.Match("关注6005190不是代码")
	if len(got) != 0 {
		t.Fatal(got)
	}
	got = m.Match("关注600519走势")
	if len(got) != 1 || got[0] != "sh600519" {
		t.Fatal(got)
	}
}

func TestMatcherLongestName(t *testing.T) {
	m := NewMatcher([]Target{
		{Full: "sz000001", Name: "平安银行"},
		{Full: "sh601318", Name: "中国平安"},
	})
	got := m.Match("平安银行发布公告")
	if len(got) != 1 || got[0] != "sz000001" {
		t.Fatalf("got %v", got)
	}
}

func TestMatcherShortWhitelist(t *testing.T) {
	m := NewMatcher([]Target{{Full: "sh601318", Name: "平安"}})
	got := m.Match("平安寿险")
	if len(got) != 1 {
		t.Fatal(got)
	}
}
