package news

import (
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"strconv"
)

// clsQueryString 按字母序拼接查询参数(不含 sign)。
func clsQueryString(lastTime int64, rn int) string {
	return fmt.Sprintf(
		"app=CailianpressWeb&category=&last_time=%s&os=web&rn=%d&sv=8.4.6",
		strconv.FormatInt(lastTime, 10),
		rn,
	)
}

// CLSSign 财联社 roll 接口 sign=md5( sha1 十六进制小写字符串 ) 的十六进制小写。
func CLSSign(lastTime int64, rn int) string {
	qs := clsQueryString(lastTime, rn)
	sum := sha1.Sum([]byte(qs))
	hexSha := hex.EncodeToString(sum[:])
	md := md5.Sum([]byte(hexSha))
	return hex.EncodeToString(md[:])
}

func clsRollURL(lastTime int64, rn int) string {
	sign := CLSSign(lastTime, rn)
	qs := clsQueryString(lastTime, rn)
	return fmt.Sprintf("https://www.cls.cn/v1/roll/get_roll_list?%s&sign=%s", qs, sign)
}
