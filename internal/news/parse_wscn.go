package news

import (
	"encoding/json"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

func parseWSCNBody(body []byte, kw *KeywordMatcher) ([]Item, error) {
	text, ok := decodeText(body)
	if !ok {
		return nil, &data.InvalidDataError{Reason: "见闻编码"}
	}
	var root struct {
		Code int `json:"code"`
		Data struct {
			Items []struct {
				ID          int64    `json:"id"`
				Title       string   `json:"title"`
				ContentText string   `json:"content_text"`
				Content     string   `json:"content"`
				DisplayTime int64    `json:"display_time"`
				Score       int      `json:"score"`
				URI         string   `json:"uri"`
				Symbols     []string `json:"symbols"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(text), &root); err != nil {
		return nil, &data.InvalidDataError{Reason: "见闻 JSON"}
	}
	if root.Code != 20000 {
		return nil, &data.InvalidDataError{Reason: "见闻 code"}
	}
	if kw == nil {
		kw = NewKeywordMatcher(nil)
	}
	var out []Item
	for _, r := range root.Data.Items {
		content := strings.TrimSpace(r.ContentText)
		if content == "" {
			content = stripHTML(r.Content)
		}
		title, content := mergeTitleContent(r.Title, content)
		lv := wscnScoreLevel(r.Score)
		kwl, hits := kw.LevelFor(title, content)
		lv = FinalLevel(lv, kwl)
		var stocks []string
		for _, sym := range r.Symbols {
			sym = strings.TrimSpace(strings.ToLower(sym))
			if sym == "" {
				continue
			}
			if len(sym) == 8 && (strings.HasPrefix(sym, "sh") || strings.HasPrefix(sym, "sz") || strings.HasPrefix(sym, "bj")) {
				stocks = append(stocks, sym)
				continue
			}
			if full := codeToFull(sym); full != "" {
				stocks = append(stocks, full)
			}
		}
		stocks = mergeStockLists(stocks, extractSixDigitCodes(title+content))
		url := r.URI
		if !strings.HasPrefix(url, "http") {
			url = "https://wallstreetcn.com/livenews/" + strconv.FormatInt(r.ID, 10)
		}
		out = append(out, Item{
			ID:       string(SourceWSCN) + ":" + strconv.FormatInt(r.ID, 10),
			Sources:  []SourceID{SourceWSCN},
			Time:     time.Unix(r.DisplayTime, 0),
			Title:    title,
			Content:  content,
			Level:    lv,
			URL:      url,
			Stocks:   stocks,
			Keywords: hits,
		})
	}
	return out, nil
}

func stripHTML(s string) string {
	s = htmlTagRe.ReplaceAllString(s, "")
	return strings.TrimSpace(html.UnescapeString(s))
}

func wscnScoreLevel(score int) Level {
	switch {
	case score >= 3:
		return LevelCritical
	case score >= 2:
		return LevelImportant
	default:
		return LevelNormal
	}
}
