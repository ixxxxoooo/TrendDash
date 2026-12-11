package data

import (
	"encoding/json"
	"math"
	"net/url"
	"strconv"
	"strings"
)

// chunk 将切片按固定大小分块;size<=0 时整块返回。
func chunk[T any](items []T, size int) [][]T {
	if len(items) == 0 {
		return nil
	}
	if size <= 0 {
		return [][]T{items}
	}
	var out [][]T
	for i := 0; i < len(items); i += size {
		end := i + size
		if end > len(items) {
			end = len(items)
		}
		out = append(out, items[i:end])
	}
	return out
}

// encodeQuery 对关键字做 URL 查询参数编码。
func encodeQuery(text string) string {
	// 与 Swift 一致:允许查询字符,但排除 &=+#
	return url.QueryEscape(text)
}

// parseDouble 将 JSON 数字或字符串转为 float64;东财停牌为 "-"。
func parseDouble(v any) (float64, bool) {
	if v == nil {
		return 0, false
	}
	switch x := v.(type) {
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return 0, false
		}
		return x, true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case string:
		if x == "-" || x == "" {
			return 0, false
		}
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	default:
		return 0, false
	}
}

// splitLines 按换行或分号拆行情文本行。
func splitLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var out []string
	for _, part := range strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == ';' }) {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// floatPtr 返回指向 v 的指针。
func floatPtr(v float64) *float64 { return &v }

// intPtr 返回指向 v 的指针。
func intPtr(v int) *int { return &v }
