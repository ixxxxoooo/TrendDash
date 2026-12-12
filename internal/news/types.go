package news

import (
	"context"
	"time"
)

// SourceID 快讯来源标识。
type SourceID string

const (
	SourceCLS  SourceID = "cls"
	SourceSina SourceID = "sina"
	SourceJQKA SourceID = "jqka"
	SourceWSCN SourceID = "wscn"
)

// AllSources 全部来源(合并优先级亦为该顺序:靠前优先保留正文)。
var AllSources = []SourceID{SourceCLS, SourceSina, SourceJQKA, SourceWSCN}

// Title 界面展示名。
func (s SourceID) Title() string {
	switch s {
	case SourceCLS:
		return "财联社"
	case SourceSina:
		return "新浪7x24"
	case SourceJQKA:
		return "同花顺"
	case SourceWSCN:
		return "华尔街见闻"
	default:
		return string(s)
	}
}

// Level 重要程度。
type Level int

const (
	LevelNormal    Level = 0
	LevelImportant Level = 1
	LevelCritical  Level = 2
)

// Item 一条快讯。
type Item struct {
	ID       string     `json:"id"`
	Sources  []SourceID `json:"sources"`
	Time     time.Time  `json:"time"`
	Title    string     `json:"title"`
	Content  string     `json:"content"`
	Level    Level      `json:"level"`
	URL      string     `json:"url,omitempty"`
	Stocks   []string   `json:"stocks,omitempty"`
	Keywords []string   `json:"-"` // 运行时命中关键词,不落盘
}

// Fetcher 单源拉取。
type Fetcher interface {
	ID() SourceID
	Fetch(ctx context.Context, since time.Time, limit int) ([]Item, error)
}

// Filter 列表筛选。
type Filter struct {
	MinLevel   Level
	OnlyStocks []string
	Sources    []SourceID
	Query      string
	Limit      int
}
