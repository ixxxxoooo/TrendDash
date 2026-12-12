// Package news 提供快讯(电报)的数据拉取、本地存储与提醒策略,不含界面与系统通知投递。
//
// 聚合财联社、新浪 7×24、同花顺 7×24、华尔街见闻等公开接口;同一事件多源转载时在 Store 内合并(优先财联社正文)。
// GUI 层负责 macOS 通知、轮询间隔与夜间免打扰;本包提供 Poller、AlertPolicy 与 PlanNotifications。
//
// # 实测数据源(需 TRENDDASH_LIVE=1 跑 live_test.go 复核,结论以最近一次 live 为准,2026-12-12)
//
//   - 新浪 7×24(zhibo.sina.com.cn/api/zhibo/feed,zhibo_id=152): 可用,无需签名;tag 含「焦点」等标记;
//     ext.stocks 可带 A 股/美股关联。稳定,适合作兜底。
//   - 同花顺(news.10jqka.com.cn/tapp/news/push/stock/): 可用,需 Referer(同花顺资讯域);
//     正文多转载财联社。import/color 可辅助重要度。
//   - 华尔街见闻(api-one-wscn.awtmt.com/apiv1/content/lives): 可用;channel 可选 global-channel / a-stock-channel 等;
//     score 越高越重要,偏宏观与海外。
//   - 财联社(www.cls.cn/v1/roll/get_roll_list): 可用但依赖网页 sign=md5(sha1_hex(按字母序参数串));
//     算法属前端公开逻辑,参数或盐变更会导致签名失败 → 保留 CLSFetcher 与 Poller enabled 开关,默认可开,
//     失败时不影响其它源。
//
// 未采用: 金十 flash-api(502); 已移除的旧数据源; 财联社 nodeapi/telegraphList(404)。
//
// @author ixxxxoooo
package news
