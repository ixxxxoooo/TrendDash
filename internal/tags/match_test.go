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
	multi := []tags.Tag{
		{ID: "macd_gold", Name: "MACD金叉", Group: "动量"},
		{ID: "kdj_gold", Name: "KDJ金叉", Group: "动量"},
		{ID: "macross_gold", Name: "均线金叉", Group: "趋势"},
	}
	if !tags.Match(multi, "#金叉") {
		t.Fatal("#金叉 应匹配多种金叉标签")
	}
	volTags := []tags.Tag{
		{ID: "vol_up", Name: "放量上涨", Group: "量能"},
		{ID: "vol_up2", Name: "放量下跌", Group: "量能"},
	}
	if !tags.Match(volTags, "#放量") {
		t.Fatal("#放量 应匹配放量上涨/下跌")
	}
}
