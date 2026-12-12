package news

import (
	"strconv"
	"strings"
	"unicode"
)

// A 股 6 位代码 → 带交易所前缀。
func codeToFull(code string) string {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return ""
	}
	if _, err := strconv.Atoi(code); err != nil {
		return ""
	}
	switch code[0] {
	case '6':
		return "sh" + code
	case '0', '3':
		return "sz" + code
	case '4', '8':
		return "bj" + code
	default:
		return ""
	}
}

// extractSixDigitCodes 从正文提取 6 位 A 股代码(边界检查)。
func extractSixDigitCodes(text string) []string {
	runes := []rune(text)
	seen := make(map[string]bool)
	var out []string
	for i := 0; i+6 <= len(runes); i++ {
		if i > 0 && unicode.IsDigit(runes[i-1]) {
			continue
		}
		ok := true
		for j := 0; j < 6; j++ {
			if !unicode.IsDigit(runes[i+j]) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		if i+6 < len(runes) && unicode.IsDigit(runes[i+6]) {
			continue
		}
		code := string(runes[i : i+6])
		if full := codeToFull(code); full != "" && !seen[full] {
			seen[full] = true
			out = append(out, full)
		}
	}
	return out
}

func mergeStockLists(a, b []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, s := range append(a, b...) {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}
