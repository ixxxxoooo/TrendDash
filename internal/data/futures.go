package data

// FuturesExchangeName 由东财 secid 返回交易所展示名(上期所、COMEX 等)。
// 占位实现:完整的品种目录(FuturesCatalog)由数据层任务移植,见 TrendDash 的 FuturesCatalog.swift。
func FuturesExchangeName(secid string) string { return "期货" }

// SearchFuturesCatalog 在本地品种目录中按名称/代码/拼音检索期货与全球指数(无需网络)。
// 占位实现:由数据层任务按 FuturesCatalog.swift 移植后替换。
func SearchFuturesCatalog(keyword string) []SearchResult { return nil }

// FuturesPreset 品种目录中的一个预置品种。
type FuturesPreset struct {
	Name   string // 展示名,如「纽约金」
	Secid  string // 东财 secid,如 "101.GC00Y"
	Pinyin string // 拼音首字母(大小写不敏感)
}

// FuturesGroupSeed 首次启动预置的一个分组(名称 + 其中的品种)。
type FuturesGroupSeed struct {
	Name    string
	Presets []FuturesPreset
}

// FuturesGroupSeeds 预置分组种子(对应 FuturesCatalog.groupSeeds)。
// 占位实现:由数据层任务移植后替换。
func FuturesGroupSeeds() []FuturesGroupSeed { return nil }
