// Package data 是行情数据层:把不同数据源(腾讯 / 新浪 / 雅虎 / TradingView ……)
// 统一封装成同一套 Provider 接口,上层只依赖 Router,不关心具体数据源。
//
// # 分层
//
//	界面 / QuoteStore
//	      │  Router.Quotes / Minute / KLine / Search
//	      ▼
//	DefaultRouter  —— 按能力 + 覆盖度挑选数据源,故障转移、熔断、对冲请求、健康排序、数据校验、缺失补齐
//	      │  Provider.FetchXxx
//	      ▼
//	Provider(每个数据源一个适配器)
//	      │  HTTPClient.Get
//	      ▼
//	RetryHTTPClient —— 网络错误 / 5xx / 429 / 空响应自动重试(短退避,尊重 ctx)
//	      ▼
//	NetHTTPClient
//
// # 接入一个新数据源(只需 3 步)
//
//  1. 新建 xxx.go,定义结构体并内嵌 UnsupportedProvider:
//     它已为 Provider 的所有方法提供「不支持」的默认实现,只需覆盖该数据源真正支持的那几个,
//     并实现 ID() / Capabilities() / CanServe()。把响应解析成 Quote / MinuteSeries / KLineSeries。
//  2. 在 ProviderID 常量里加一个标识,并在 DisplayName 里加展示名。
//  3. 在 registry.go 的 init 里调用 RegisterProvider(id, 优先级, 工厂函数)。
//
// 其余(重试、故障转移、熔断、校验、缺失补齐、设置页状态展示)都由统一层完成,无需改动。
package data
