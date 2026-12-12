package lhb

import (
	"bytes"
	"io"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// decodePage 解码新浪/同花顺页面:优先 UTF-8,否则 GB18030。
func decodePage(data []byte) string {
	if utf8.Valid(data) && !strings.ContainsRune(string(data), '\uFFFD') {
		return string(data)
	}
	if s, ok := decodeGBK(data); ok {
		return s
	}
	return string(data)
}

func decodeGBK(data []byte) (string, bool) {
	if len(data) == 0 {
		return "", false
	}
	r := transform.NewReader(bytes.NewReader(data), simplifiedchinese.GB18030.NewDecoder())
	buf, err := io.ReadAll(r)
	if err != nil || len(buf) == 0 {
		return "", false
	}
	return string(buf), true
}
