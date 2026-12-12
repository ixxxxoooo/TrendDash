package tags

// Tone 标签色调:偏多/偏空/注意/中性。
type Tone string

const (
	ToneUp   Tone = "up"
	ToneDown Tone = "down"
	ToneWarn Tone = "warn"
	ToneFlat Tone = "flat"
)

// Tag 一条已触发的技术标签。
type Tag struct {
	ID    string // 稳定标识,如 macd_gold、h250
	Name  string // 列表短文案,≤8 个汉字
	Tone  Tone
	Group string // 趋势 / 动量 / 量能 / 形态 / 事件
	Why   string // 触发依据(含量化数值)
	How   string // 怎么参考、局限
}

// Options 计算选项(涨跌停、龙虎榜等由调用方传入)。
type Options struct {
	OnLHB     bool                 // 近 5 日登上龙虎榜
	LimitUp   bool                 // 今日涨停
	LimitDown bool                 // 今日跌停
	ST        bool                 // ST 股(仅留作扩展,涨跌停由 Limit* 传入)
	Enabled   func(id string) bool // 按规则 ID 开关,nil=全开
	Max       int                  // 最多返回条数,0=不限
}

// Rule 设置页展示的一条规则(一类标签的开关)。
type Rule struct {
	ID    string
	Name  string
	Group string
	Tone  Tone
	Desc  string
}

// Hint 指标或统计项的悬停说明。
type Hint struct {
	Key     string
	Title   string
	What    string
	How     []string
	Caution string
}
