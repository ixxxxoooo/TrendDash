// Package intraday 提供 A 股「5 日连续分时」解析/拉取与盘前集合竞价过程本机采样。
//
// # 腾讯 5 日分时
//
// 接口: GET https://web.ifzq.gtimg.cn/appstock/app/day/query?code=<sh600519>
// 响应 data.<code>.data[] 为最近 5 个交易日,日期字段降序;解析后 FiveDay.Days 为升序。
// 每日除分时数组外还有 prec(昨收,字符串);最新一日的昨收亦与 qt 数组下标 4 一致。
// 每行 "HHmm 价格 累计成交量(手) 累计成交额(元)",量额为当日累计,需差分为每分钟量额。
// 首行 0930 为集合竞价撮合(开盘价),单独写入 Auction,不作为 9:30 普通分钟量。
//
// # 联网实测(TRENDDASH_LIVE=1,live_test.go,2026-12-12 周六)
//
//   - sh600519 沪主板:5 日完整,prec/qt 昨收可用,0930 竞价额等于该行累计额。
//   - sz300750 创业板:同上。
//   - sh510300 沪 ETF:同上(价格 3 位小数)。
//   - sh000001 上证综指:同上;分时含累计量额(可差分),均价仍不填(nil)。
//   - bj920799 北交所:5 日与 prec 可用;分时行常为 3 段(无累计成交额),竞价额/占比/Ratio 可能为 0。
//   - 期货/全球指数(sym.IsFuture):接口不适用,FetchFiveDay 返回 data.ErrUnsupported。
//
// # 集合竞价过程
//
// 9:15–9:25 的虚拟匹配价/量无免费历史接口,需交易时段盘前对本机 Recorder 轮询采样;
// **交易时段未实测**(周六无法验证实时行情字段)。Recorder 仅在 InAuctionWindow 内写入。
//
// @author ixxxxoooo
package intraday
