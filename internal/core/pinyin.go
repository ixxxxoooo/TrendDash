package core

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mozillazg/go-pinyin"
)

// 多音字词组首字母修正(与 Swift Pinyin.polyphonic 对齐)。
var polyphonic = []struct {
	word, abbr string
}{
	{"银行", "yh"}, {"重庆", "cq"}, {"长江", "cj"}, {"长城", "cc"}, {"长春", "cc"}, {"长安", "ca"},
	{"长虹", "ch"}, {"厦门", "xm"}, {"朝阳", "cy"}, {"曾", "z"}, {"蚌埠", "bb"}, {"六安", "la"},
}

var pinyinArgs = pinyin.NewArgs()

// PinyinInitials 返回中文名的拼音首字母(小写);字母数字原样小写,其他符号忽略。
func PinyinInitials(name string) string {
	var b strings.Builder
	rest := name
	for rest != "" {
		matched := false
		for _, p := range polyphonic {
			if strings.HasPrefix(rest, p.word) {
				b.WriteString(p.abbr)
				rest = rest[len(p.word):]
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		r, size := utf8.DecodeRuneInString(rest)
		rest = rest[size:]
		if r == utf8.RuneError && size == 0 {
			break
		}
		if unicode.Is(unicode.Han, r) {
			py := pinyin.SinglePinyin(r, pinyinArgs)
			if len(py) > 0 && py[0] != "" {
				b.WriteByte(py[0][0])
			}
		} else if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// MatchItem 本地过滤:名称、代码、拼音首字母任一包含关键字(忽略大小写)。
func MatchItem(it WatchItem, keyword string) bool {
	key := strings.TrimSpace(keyword)
	if key == "" {
		return true
	}
	lower := strings.ToLower(key)
	name := it.Name
	if containsFold(name, key) {
		return true
	}
	code := it.Symbol.DisplayCode()
	if strings.Contains(code, key) || strings.Contains(strings.ToLower(code), lower) {
		return true
	}
	py := it.Pinyin
	if py == "" {
		py = PinyinInitials(name)
	}
	return strings.HasPrefix(strings.ToLower(py), lower)
}

func containsFold(hay, needle string) bool {
	return strings.Contains(strings.ToLower(hay), strings.ToLower(needle))
}
