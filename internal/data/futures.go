package data

// FuturesExchangeName 由东财 secid 返回交易所展示名(上期所、COMEX 等)。
// 占位实现:完整的品种目录(FuturesCatalog)由数据层任务移植,见 TrendDash 的 FuturesCatalog.swift。
func FuturesExchangeName(secid string) string { return "期货" }
