package gui

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// settingsSearch 设置页关键字过滤(按分区标题与每行标题/说明匹配)。
type settingsSearch struct {
	q *ui.Signal[string]
}

func newSettingsSearch(q *ui.Signal[string]) *settingsSearch { return &settingsSearch{q: q} }

func (ss *settingsSearch) query() string {
	return strings.TrimSpace(strings.ToLower(ss.q.Get()))
}

func (ss *settingsSearch) matchParts(secTitle string, parts ...string) bool {
	q := ss.query()
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(secTitle), q) {
		return true
	}
	for _, p := range parts {
		p = strings.TrimSpace(anyString(p))
		if p == "" {
			continue
		}
		if strings.Contains(strings.ToLower(p), q) {
			return true
		}
	}
	return false
}

func anyString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case func() string:
		return t()
	default:
		return ""
	}
}

// rowMatch 某一行是否应在当前搜索词下显示。
func (ss *settingsSearch) rowMatch(secTitle, label, desc any) func() bool {
	title := anyString(secTitle)
	return func() bool { return ss.matchParts(title, anyString(label), anyString(desc)) }
}

// secMatch 整个分区是否应显示(标题命中则整块保留)。
func (ss *settingsSearch) secMatch(secTitle string, rows ...func() bool) func() bool {
	return func() bool {
		q := ss.query()
		if q == "" {
			return true
		}
		if strings.Contains(strings.ToLower(secTitle), q) {
			return true
		}
		for _, row := range rows {
			if row != nil && row() {
				return true
			}
		}
		return false
	}
}
