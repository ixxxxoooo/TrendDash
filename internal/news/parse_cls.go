package news

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func parseCLSBody(body []byte, kw *KeywordMatcher) ([]Item, error) {
	text, ok := decodeText(body)
	if !ok {
		return nil, &data.InvalidDataError{Reason: "财联社编码"}
	}
	var root struct {
		Errno any `json:"errno"`
		Data  struct {
			RollData []struct {
				ID       int64  `json:"id"`
				Ctime    int64  `json:"ctime"`
				Level    string `json:"level"`
				Title    string `json:"title"`
				Content  string `json:"content"`
				Bold     int    `json:"bold"`
				ShareURL string `json:"shareurl"`
				Stocks   []struct {
					StockID   string `json:"StockID"`
					StockCode string `json:"stock_code"`
					Code      string `json:"code"`
				} `json:"stock_list"`
			} `json:"roll_data"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(text), &root); err != nil {
		return nil, &data.InvalidDataError{Reason: "财联社 JSON"}
	}
	if !clsErrnoOK(root.Errno) {
		return nil, &data.InvalidDataError{Reason: "财联社 errno"}
	}
	if kw == nil {
		kw = NewKeywordMatcher(nil)
	}
	var out []Item
	for _, r := range root.Data.RollData {
		title, content := mergeTitleContent(r.Title, r.Content)
		lv := clsLevel(r.Level, r.Bold)
		kwl, hits := kw.LevelFor(title, content)
		lv = FinalLevel(lv, kwl)
		var stocks []string
		for _, s := range r.Stocks {
			code := firstNonEmpty(s.StockCode, s.StockID, s.Code)
			if full := codeToFull(strings.TrimSpace(code)); full != "" {
				stocks = append(stocks, full)
			}
		}
		stocks = mergeStockLists(stocks, extractSixDigitCodes(title+content))
		t := time.Unix(r.Ctime, 0)
		out = append(out, Item{
			ID:       string(SourceCLS) + ":" + strconv.FormatInt(r.ID, 10),
			Sources:  []SourceID{SourceCLS},
			Time:     t,
			Title:    title,
			Content:  content,
			Level:    lv,
			URL:      r.ShareURL,
			Stocks:   stocks,
			Keywords: hits,
		})
	}
	return out, nil
}

func clsErrnoOK(errno any) bool {
	switch v := errno.(type) {
	case float64:
		return int(v) == 0
	case string:
		return v == "0" || v == ""
	default:
		return false
	}
}

func clsLevel(level string, bold int) Level {
	switch strings.ToUpper(strings.TrimSpace(level)) {
	case "A":
		return LevelCritical
	case "B":
		return LevelImportant
	default:
		if bold > 0 {
			return LevelCritical
		}
		return LevelNormal
	}
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
