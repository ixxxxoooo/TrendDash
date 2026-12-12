package news

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// Target 自选标的(用于正文关联)。
type Target struct {
	Full string
	Name string
}

// Matcher 在快讯正文中匹配自选标的。
type Matcher struct {
	byFull map[string]string
	names  []namedTarget
	short  map[string]string // 白名单短名称 → Full
}

type namedTarget struct {
	name string
	full string
	len  int
}

// NewMatcher 构造匹配器;list 为自选标的列表。
func NewMatcher(list []Target) *Matcher {
	m := &Matcher{
		byFull: make(map[string]string),
		short:  make(map[string]string),
	}
	for _, t := range list {
		full := strings.TrimSpace(t.Full)
		name := strings.TrimSpace(t.Name)
		if full != "" {
			m.byFull[full] = name
		}
		if name == "" {
			continue
		}
		rlen := utf8.RuneCountInString(name)
		if rlen < 3 {
			m.short[name] = full
			continue
		}
		m.names = append(m.names, namedTarget{name: name, full: full, len: rlen})
	}
	sort.Slice(m.names, func(i, j int) bool {
		if m.names[i].len != m.names[j].len {
			return m.names[i].len > m.names[j].len
		}
		return m.names[i].name < m.names[j].name
	})
	return m
}

// Match 返回正文中命中的自选标的 Full 列表(去重)。
func (m *Matcher) Match(text string) []string {
	if m == nil {
		return nil
	}
	seen := make(map[string]bool)
	var out []string
	add := func(full string) {
		if full == "" || seen[full] {
			return
		}
		seen[full] = true
		out = append(out, full)
	}
	for _, full := range extractSixDigitCodes(text) {
		if _, ok := m.byFull[full]; ok {
			add(full)
		}
	}
	// 最长名称优先,避免短名误吸更长公司名中的子串(已按长度排序,只取最长命中)。
	type hit struct {
		start, end int
		full       string
	}
	var hits []hit
	for _, nt := range m.names {
		idx := 0
		for {
			p := strings.Index(text[idx:], nt.name)
			if p < 0 {
				break
			}
			start := idx + p
			end := start + len(nt.name)
			hits = append(hits, hit{start: start, end: end, full: nt.full})
			idx = end
		}
	}
	for name, full := range m.short {
		if strings.Contains(text, name) {
			add(full)
		}
	}
	if len(hits) > 0 {
		sort.Slice(hits, func(i, j int) bool {
			li := hits[i].end - hits[i].start
			lj := hits[j].end - hits[j].start
			if li != lj {
				return li > lj
			}
			return hits[i].start < hits[j].start
		})
		used := [][2]int{}
		for _, h := range hits {
			overlap := false
			for _, u := range used {
				if !(h.end <= u[0] || h.start >= u[1]) {
					overlap = true
					break
				}
			}
			if overlap {
				continue
			}
			used = append(used, [2]int{h.start, h.end})
			add(h.full)
		}
	}
	return out
}
