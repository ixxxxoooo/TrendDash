package data

// FuturesExchangeName 由东财 secid 返回交易所展示名(上期所、COMEX 等)。
// 占位实现:完整的品种目录(FuturesCatalog)由数据层任务移植,见 TrendDash 的 FuturesCatalog.swift。
func FuturesExchangeName(secid string) string { return "期货" }

// SearchFuturesCatalog 在本地品种目录中按名称/代码/拼音检索期货与全球指数(无需网络)。
// 占位实现:由数据层任务按 FuturesCatalog.swift 移植后替换。
func SearchFuturesCatalog(keyword string) []SearchResult { return nil }
