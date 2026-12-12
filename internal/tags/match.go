package tags

import (
	"strings"
)

// Match 标签过滤:query 可带 #,匹配 Name、ID、Group(子串,忽略大小写);空串不匹配。
func Match(tags []Tag, query string) bool {
	q := strings.TrimSpace(query)
	if q == "" {
		return false
	}
	if strings.HasPrefix(q, "#") {
		q = strings.TrimSpace(q[1:])
		if q == "" {
			return false
		}
	}
	q = strings.ToLower(q)
	for _, t := range tags {
		if strings.Contains(strings.ToLower(t.Name), q) ||
			strings.Contains(strings.ToLower(t.ID), q) ||
			strings.Contains(strings.ToLower(t.Group), q) {
			return true
		}
	}
	return false
}
