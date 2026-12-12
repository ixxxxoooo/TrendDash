package data

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ProviderID 数据源标识。
type ProviderID string

const (
	ProviderTencent     ProviderID = "tencent"
	ProviderSina        ProviderID = "sina"
	ProviderEastmoney   ProviderID = "eastmoney"
	ProviderYahoo       ProviderID = "yahoo"
	ProviderTradingView ProviderID = "tradingview"
)

// AllProviders 当前启用的数据源(默认优先级顺序)。
var AllProviders = []ProviderID{ProviderTencent, ProviderSina, ProviderThs, ProviderYahoo, ProviderTradingView}

// DisplayName 界面展示名。
func (p ProviderID) DisplayName() string {
	switch p {
	case ProviderTencent:
		return "腾讯"
	case ProviderSina:
		return "新浪"
	case ProviderEastmoney:
		return "东财"
	case ProviderYahoo:
		return "雅虎"
	case ProviderTradingView:
		return "TradingView"
	case ProviderThs:
		return "同花顺"
	}
	return string(p)
}

// Capability 数据源能力。
type Capability int

const (
	CapQuotes Capability = iota
	CapMinute
	CapSearch
	// CapFuturesQuotes 期货/全球指数的实时行情、分时、搜索。
	CapFuturesQuotes
	CapFuturesMinute
	CapFuturesSearch
	// CapKLine 日/周/月 K 线(含期货与全球指数)。
	CapKLine
)

// 数据源错误。
var (
	ErrEmptyResponse = errors.New("响应为空")
	ErrUnsupported   = errors.New("数据源不支持该能力")
)

// HTTPStatusError HTTP 状态码异常。
type HTTPStatusError struct{ Code int }

func (e *HTTPStatusError) Error() string { return fmt.Sprintf("HTTP 状态异常: %d", e.Code) }

// InvalidDataError 数据无效(解析失败、字段缺失等)。
type InvalidDataError struct{ Reason string }

func (e *InvalidDataError) Error() string { return "数据无效: " + e.Reason }

// AllSourcesFailedError 所有数据源均不可用。
type AllSourcesFailedError struct{ Reason string }

func (e *AllSourcesFailedError) Error() string { return "所有数据源均不可用: " + e.Reason }

// HTTPClient HTTP 客户端抽象,便于单元测试注入。
type HTTPClient interface {
	// Get 发送 GET 请求并返回响应体;状态码非 2xx 返回 *HTTPStatusError,空响应返回 ErrEmptyResponse。
	// headers 可为 nil。
	Get(ctx context.Context, url string, headers map[string]string) ([]byte, error)
}

// Provider 行情数据源。不支持的能力返回 ErrUnsupported。
type Provider interface {
	ID() ProviderID
	Capabilities() map[Capability]bool
	// CanServe 是否能服务某个具体标的(默认只看能力集)。
	// 例如新浪只有部分外盘分时、雅虎兜底日韩指数等,路由据此在发请求前过滤,避免无意义的失败计数污染熔断统计。
	CanServe(c Capability, sym *Symbol) bool

	FetchQuotes(ctx context.Context, symbols []Symbol) ([]Quote, error)
	FetchMinute(ctx context.Context, sym Symbol) (MinuteSeries, error)
	FetchKLine(ctx context.Context, sym Symbol, period KLinePeriod) (KLineSeries, error)
	Search(ctx context.Context, keyword string) ([]SearchResult, error)
	SearchFutures(ctx context.Context, keyword string) ([]SearchResult, error)
}

// Routed 路由结果:带数据源与耗时信息。
type Routed[T any] struct {
	Value    T
	Provider ProviderID
	Latency  time.Duration
}

// BreakerState 熔断器状态。
type BreakerState string

const (
	BreakerClosed   BreakerState = "closed"
	BreakerOpen     BreakerState = "open"
	BreakerHalfOpen BreakerState = "halfOpen"
)

// ProviderStatus 数据源运行状态(设置页展示)。
type ProviderStatus struct {
	ID           ProviderID
	EWMALatency  time.Duration
	SuccessRate  float64
	Breaker      BreakerState
	LastError    string
	LastSuccess  time.Time
	TotalRequest int
}

// Router 高可用路由:多源故障转移 + 熔断 + 健康排序 + 对冲请求 + 数据校验。
// 实现见 router.go,全部方法并发安全。
type Router interface {
	// Quotes 批量获取行情。A 股与期货分别路由,再合并结果;任一类别成功即返回成功,全部失败才返回错误。
	Quotes(ctx context.Context, symbols []Symbol) (Routed[[]Quote], error)
	// Minute 获取当日分时。
	Minute(ctx context.Context, sym Symbol) (Routed[MinuteSeries], error)
	// KLine 获取日/周/月 K 线。
	KLine(ctx context.Context, sym Symbol, period KLinePeriod) (Routed[KLineSeries], error)
	// Search 搜索 A 股(含指数/ETF)。
	Search(ctx context.Context, keyword string) (Routed[[]SearchResult], error)
	// SearchFutures 搜索期货与全球指数。
	SearchFutures(ctx context.Context, keyword string) (Routed[[]SearchResult], error)
	// Statuses 各数据源当前状态(按默认优先级顺序)。
	Statuses() []ProviderStatus
}
