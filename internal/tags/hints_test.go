package tags_test

import (
	"strings"
	"testing"

	"github.com/ixxxxoooo/TrendDash/internal/tags"
)

func TestAllHintsComplete(t *testing.T) {
	required := []string{
		"换手率", "量比", "市盈率(动)", "市净率", "总市值", "流通市值", "涨停价", "跌停价",
		"振幅", "成交额", "成交量", "委比", "MA", "MACD", "KDJ", "RSI", "BOLL", "竞价",
		"MA5", "MA10", "MA20", "复权", "五档盘口", "主力资金", "龙虎榜", "融资融券",
	}
	seen := map[string]bool{}
	for _, h := range tags.AllHints() {
		if strings.TrimSpace(h.Key) == "" || strings.TrimSpace(h.Title) == "" || strings.TrimSpace(h.What) == "" {
			t.Fatalf("Hint 字段不完整: %+v", h)
		}
		if len(h.How) == 0 {
			t.Fatalf("Hint %s 缺少 How", h.Key)
		}
		seen[h.Key] = true
	}
	for _, k := range required {
		if !seen[k] {
			t.Fatalf("缺少 Hint key: %s", k)
		}
		if _, ok := tags.HintFor(k); !ok {
			t.Fatalf("HintFor 找不到 %s", k)
		}
	}
}
