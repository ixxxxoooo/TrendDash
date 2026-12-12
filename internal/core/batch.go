package core

import (
	"strings"
	"unicode"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

// 批量添加:把粘贴的一段文本拆成若干「代码 / 名称 / 拼音」,逐个解析后统一加入某个分类。

// BatchMax 一次批量添加最多处理的条目数(超出部分忽略,避免一次发起过多搜索)。
const BatchMax = 60

// BatchStatus 一个条目的解析结果。
type BatchStatus int

const (
	BatchOK     BatchStatus = iota // 可添加
	BatchDup                       // 已在目标分类里
	BatchRepeat                    // 在本次输入里重复出现
	BatchBad                       // 无法识别
)

// BatchRow 批量添加预览里的一行。
type BatchRow struct {
	Token  string
	Status BatchStatus
	Result data.SearchResult // Status 为 BatchOK / BatchDup / BatchRepeat 时有效
}

// SplitBatch 按空白与常见分隔符(, ,;;、|)拆分文本,保留顺序与重复项,最多 BatchMax 个。
// truncated 表示输入超出上限被截断。
func SplitBatch(text string) (tokens []string, truncated bool) {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		switch r {
		case ',', '，', ';', '；', '、', '|', '\n', '\r', '\t':
			return true
		}
		return unicode.IsSpace(r)
	})
	for _, f := range fields {
		f = strings.Trim(f, "\"'“”‘’()()[]【】")
		if f == "" {
			continue
		}
		if len(tokens) >= BatchMax {
			return tokens, true
		}
		tokens = append(tokens, f)
	}
	return tokens, false
}

// ClassifyBatch 在解析结果基础上判定每个条目的状态。
// resolved 返回 token 对应的标的(无法识别返回 false);inTarget 判断标的是否已在目标分类中。
func ClassifyBatch(tokens []string, resolved func(token string) (data.SearchResult, bool), inTarget func(data.Symbol) bool) []BatchRow {
	seen := map[data.Symbol]bool{}
	rows := make([]BatchRow, 0, len(tokens))
	for _, t := range tokens {
		r, ok := resolved(t)
		switch {
		case !ok:
			rows = append(rows, BatchRow{Token: t, Status: BatchBad})
		case seen[r.Symbol]:
			rows = append(rows, BatchRow{Token: t, Status: BatchRepeat, Result: r})
		case inTarget != nil && inTarget(r.Symbol):
			seen[r.Symbol] = true
			rows = append(rows, BatchRow{Token: t, Status: BatchDup, Result: r})
		default:
			seen[r.Symbol] = true
			rows = append(rows, BatchRow{Token: t, Status: BatchOK, Result: r})
		}
	}
	return rows
}

// BatchAddable 返回可添加的条目。
func BatchAddable(rows []BatchRow) []data.SearchResult {
	var out []data.SearchResult
	for _, r := range rows {
		if r.Status == BatchOK {
			out = append(out, r.Result)
		}
	}
	return out
}
