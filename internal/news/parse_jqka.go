package news

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func parseJQKABody(body []byte, kw *KeywordMatcher) ([]Item, error) {
	text, ok := decodeText(body)
	if !ok {
		return nil, &data.InvalidDataError{Reason: "同花顺编码"}
	}
	if strings.Contains(text, "Nginx forbidden") {
		return nil, &data.InvalidDataError{Reason: "同花顺拒绝"}
	}
	var root struct {
		Code string `json:"code"`
		Data struct {
			List []struct {
				ID     string `json:"id"`
				Title  string `json:"title"`
				Digest string `json:"digest"`
				Short  string `json:"short"`
				URL    string `json:"url"`
				Ctime  any    `json:"ctime"`
				Import string `json:"import"`
				Color  string `json:"color"`
				Stock  []struct {
					Code string `json:"code"`
				} `json:"stock"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(text), &root); err != nil {
		return nil, &data.InvalidDataError{Reason: "同花顺 JSON"}
	}
	if root.Code != "" && root.Code != "200" {
		return nil, &data.InvalidDataError{Reason: "同花顺 code"}
	}
	if kw == nil {
		kw = NewKeywordMatcher(nil)
	}
	var out []Item
	for _, r := range root.Data.List {
		bodyText := firstNonEmpty(r.Digest, r.Short)
		title, content := mergeTitleContent(r.Title, bodyText)
		lv := jqkaLevel(r.Import, r.Color)
		kwl, hits := kw.LevelFor(title, content)
		lv = FinalLevel(lv, kwl)
		var stocks []string
		for _, s := range r.Stock {
			if full := codeToFull(strings.TrimSpace(s.Code)); full != "" {
				stocks = append(stocks, full)
			}
		}
		stocks = mergeStockLists(stocks, extractSixDigitCodes(title+content))
		ts := jqkaUnixTime(r.Ctime)
		out = append(out, Item{
			ID:       string(SourceJQKA) + ":" + r.ID,
			Sources:  []SourceID{SourceJQKA},
			Time:     time.Unix(ts, 0),
			Title:    title,
			Content:  content,
			Level:    lv,
			URL:      r.URL,
			Stocks:   stocks,
			Keywords: hits,
		})
	}
	return out, nil
}

func jqkaUnixTime(v any) int64 {
	switch t := v.(type) {
	case float64:
		return int64(t)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(t), 10, 64)
		return n
	case json.Number:
		n, _ := t.Int64()
		return n
	default:
		return 0
	}
}

func jqkaLevel(importance, color string) Level {
	if strings.TrimSpace(importance) == "1" {
		return LevelCritical
	}
	if strings.TrimSpace(color) == "2" {
		return LevelImportant
	}
	return LevelNormal
}
