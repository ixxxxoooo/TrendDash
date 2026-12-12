package lhb

import (
	"strconv"
	"strings"
	"unicode"
)

// parseFloat 解析普通浮点(允许千分位、首尾空白)。
func parseFloat(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", "")
	if s == "" || s == "--" || s == "—" || s == "-" {
		return 0, false
	}
	s = strings.TrimSuffix(s, "%")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// parseWan 解析以「万元」为单位的金额;支持「万」「亿」后缀与纯数字(视为万元)。
func parseWan(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" || s == "--" || s == "—" {
		return 0, false
	}
	s = strings.ReplaceAll(s, ",", "")
	if strings.HasSuffix(s, "亿元") {
		if v, ok := parseFloat(strings.TrimSuffix(s, "亿元")); ok {
			return v * 10000, true
		}
		return 0, false
	}
	if strings.HasSuffix(s, "亿") {
		if v, ok := parseFloat(strings.TrimSuffix(s, "亿")); ok {
			return v * 10000, true
		}
		return 0, false
	}
	if strings.HasSuffix(s, "万") {
		return parseFloat(strings.TrimSuffix(s, "万"))
	}
	return parseFloat(s)
}

// stripHTMLTags 粗略去掉标签,保留文本。
func stripHTMLTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// digitsOnly 保留数字。
func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
