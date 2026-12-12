package lhb

import (
	"strings"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func normalizeCode(code string) string {
	c := digitsOnly(code)
	if len(c) == 6 {
		return c
	}
	if full := strings.ToLower(strings.TrimSpace(code)); len(full) > 2 {
		c = digitsOnly(full[2:])
		if len(c) == 6 {
			return c
		}
	}
	return ""
}

func codeToFull(code string) string {
	c := normalizeCode(code)
	if c == "" {
		return ""
	}
	sym, ok := data.ResolveCode(c)
	if !ok {
		return ""
	}
	return sym.Full()
}
