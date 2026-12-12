package tags_test

import (
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/tags"
)

func TestMatch(t *testing.T) {
	ts := []tags.Tag{{ID: "macd_gold", Name: "MACD金叉", Group: "动量"}}
	if tags.Match(ts, "") {
		t.Fatal("空串不匹配")
	}
	if !tags.Match(ts, "#金叉") {
		t.Fatal("#金叉 应匹配 Name")
	}
	if !tags.Match(ts, "MACD_GOLD") {
		t.Fatal("应忽略大小写匹配 ID")
	}
	if !tags.Match(ts, "动") {
		t.Fatal("应匹配 Group")
	}
	if tags.Match(ts, "涨停") {
		t.Fatal("不应误匹配")
	}
}
