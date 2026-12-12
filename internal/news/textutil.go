package news

import (
	"regexp"
	"strings"
	"unicode"
)

var titleBracketRe = regexp.MustCompile(`^【([^】]+)】`)

// extractBracketTitle 从正文开头提取【标题】。
func extractBracketTitle(text string) (title, rest string) {
	text = strings.TrimSpace(text)
	m := titleBracketRe.FindStringSubmatch(text)
	if len(m) < 2 {
		return "", text
	}
	title = strings.TrimSpace(m[1])
	rest = strings.TrimSpace(text[len(m[0]):])
	return title, rest
}

// mergeTitleContent 合并 API 标题与正文,去重【】段。
func mergeTitleContent(apiTitle, body string) (title, content string) {
	body = strings.TrimSpace(body)
	apiTitle = strings.TrimSpace(apiTitle)
	if apiTitle == "" {
		t, r := extractBracketTitle(body)
		return t, r
	}
	bt, br := extractBracketTitle(body)
	if bt != "" && (apiTitle == bt || strings.Contains(body, "【"+apiTitle+"】")) {
		return apiTitle, br
	}
	if strings.HasPrefix(body, "【"+apiTitle+"】") {
		_, r := extractBracketTitle(body)
		return apiTitle, r
	}
	if apiTitle != "" {
		return apiTitle, body
	}
	return "", body
}

// normalizeDedupKey 跨源去重键:去标点与空白后取前 40 个 rune。
func normalizeDedupKey(title, content string) string {
	raw := title + content
	var b strings.Builder
	n := 0
	for _, r := range raw {
		if unicode.IsPunct(r) || unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(r)
		n++
		if n >= 40 {
			break
		}
	}
	return b.String()
}

// sourcePriority 返回越小越优先。
func sourcePriority(s SourceID) int {
	for i, id := range AllSources {
		if id == s {
			return i
		}
	}
	return len(AllSources)
}

func pickPreferredBody(a, b Item) (title, content string, from SourceID) {
	pa, pb := sourcePriority(primarySource(a)), sourcePriority(primarySource(b))
	if pa <= pb {
		return a.Title, a.Content, primarySource(a)
	}
	return b.Title, b.Content, primarySource(b)
}

func primarySource(it Item) SourceID {
	if len(it.Sources) > 0 {
		best := it.Sources[0]
		bp := sourcePriority(best)
		for _, s := range it.Sources[1:] {
			if p := sourcePriority(s); p < bp {
				best, bp = s, p
			}
		}
		return best
	}
	return ""
}

func maxLevel(a, b Level) Level {
	if a > b {
		return a
	}
	return b
}

func mergeSourceLists(a, b []SourceID) []SourceID {
	seen := make(map[SourceID]bool, len(a)+len(b))
	out := make([]SourceID, 0, len(a)+len(b))
	for _, src := range append(a, b...) {
		if seen[src] {
			continue
		}
		seen[src] = true
		out = append(out, src)
	}
	return out
}

func truncateRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	i := 0
	for j := range s {
		if i == n {
			return s[:j]
		}
		i++
	}
	return s
}
