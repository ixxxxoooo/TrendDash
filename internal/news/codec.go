package news

import (
	"bytes"
	"io"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// decodeText 解码响应:优先 UTF-8(无替换字符),失败再用 GB18030。
func decodeText(data []byte) (string, bool) {
	if utf8.Valid(data) && !strings.ContainsRune(string(data), '\uFFFD') {
		return string(data), true
	}
	return decodeGBK(data)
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
