package news

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/ixxxxoooo/TrendDash/internal/chinatime"
	"github.com/ixxxxoooo/TrendDash/internal/data"
)

func parseSinaBody(body []byte, kw *KeywordMatcher) ([]Item, error) {
	text, ok := decodeText(body)
	if !ok {
		return nil, &data.InvalidDataError{Reason: "新浪编码"}
	}
	var root struct {
		Result struct {
			Status struct {
				Code int `json:"code"`
			} `json:"status"`
			Data struct {
				Feed struct {
					List []struct {
						ID         int64  `json:"id"`
						RichText   string `json:"rich_text"`
						CreateTime string `json:"create_time"`
						DocURL     string `json:"docurl"`
						Ext        string `json:"ext"`
						Tag        []struct {
							Name string `json:"name"`
						} `json:"tag"`
					} `json:"list"`
				} `json:"feed"`
			} `json:"data"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(text), &root); err != nil {
		return nil, &data.InvalidDataError{Reason: "新浪 JSON"}
	}
	if root.Result.Status.Code != 0 {
		return nil, &data.InvalidDataError{Reason: "新浪状态码"}
	}
	if kw == nil {
		kw = NewKeywordMatcher(nil)
	}
	var out []Item
	for _, r := range root.Result.Data.Feed.List {
		title, content := extractBracketTitle(r.RichText)
		if title == "" {
			title, content = mergeTitleContent("", r.RichText)
		}
		lv := sinaTagLevel(r.Tag)
		kwl, hits := kw.LevelFor(title, content)
		lv = FinalLevel(lv, kwl)
		stocks := sinaExtStocks(r.Ext)
		stocks = mergeStockLists(stocks, extractSixDigitCodes(title+content))
		t, err := time.ParseInLocation("2006-01-02 15:04:05", r.CreateTime, chinatime.Zone)
		if err != nil {
			continue
		}
		url := r.DocURL
		if url == "" {
			url = parseSinaDocURL(r.Ext)
		}
		out = append(out, Item{
			ID:       string(SourceSina) + ":" + strconv.FormatInt(r.ID, 10),
			Sources:  []SourceID{SourceSina},
			Time:     t,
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

func sinaTagLevel(tags []struct {
	Name string `json:"name"`
}) Level {
	lv := LevelNormal
	for _, t := range tags {
		switch strings.TrimSpace(t.Name) {
		case "焦点", "要闻", "重要":
			lv = maxLevel(lv, LevelCritical)
		case "宏观", "公司":
			lv = maxLevel(lv, LevelImportant)
		}
	}
	return lv
}

func sinaExtStocks(ext string) []string {
	if ext == "" {
		return nil
	}
	var meta struct {
		Stocks []struct {
			Market string `json:"market"`
			Symbol string `json:"symbol"`
		} `json:"stocks"`
	}
	if err := json.Unmarshal([]byte(ext), &meta); err != nil {
		return nil
	}
	var out []string
	for _, s := range meta.Stocks {
		m := strings.ToLower(strings.TrimSpace(s.Market))
		sym := strings.TrimSpace(s.Symbol)
		switch m {
		case "cn", "sh", "sz":
			if full := codeToFull(sym); full != "" {
				out = append(out, full)
			}
		case "us", "hk", "fund":
			continue
		default:
			if len(sym) == 6 {
				if full := codeToFull(sym); full != "" {
					out = append(out, full)
				}
			}
		}
	}
	return out
}

func parseSinaDocURL(ext string) string {
	if ext == "" {
		return ""
	}
	var meta struct {
		DocURL string `json:"docurl"`
	}
	if json.Unmarshal([]byte(ext), &meta) == nil {
		return meta.DocURL
	}
	return ""
}
