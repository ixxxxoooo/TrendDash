package news

import "strings"

// DefaultKeywords 未配置时的重要关键词兜底表。
var DefaultKeywords = []string{
	"突发", "央行", "降息", "证监会", "国务院", "涨停", "退市", "立案", "停牌", "制裁",
}

// KeywordMatcher 可配置关键词表。
type KeywordMatcher struct {
	Words []string
}

// NewKeywordMatcher 构造关键词匹配器;words 为空则用 DefaultKeywords。
func NewKeywordMatcher(words []string) *KeywordMatcher {
	w := words
	if len(w) == 0 {
		w = append([]string(nil), DefaultKeywords...)
	}
	return &KeywordMatcher{Words: w}
}

// LevelFor 根据正文关键词提升重要度。
func (k *KeywordMatcher) LevelFor(title, content string) (Level, []string) {
	if k == nil || len(k.Words) == 0 {
		return LevelNormal, nil
	}
	text := title + content
	var hit []string
	lv := LevelNormal
	for _, w := range k.Words {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		if strings.Contains(text, w) {
			hit = append(hit, w)
			lv = LevelImportant
		}
	}
	return lv, hit
}

// FinalLevel 源自带等级与关键词取较高者。
func FinalLevel(base Level, kw Level) Level {
	return maxLevel(base, kw)
}
