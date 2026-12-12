package data

import (
	"sort"
	"sync"
)

// ProviderFactory 用统一的 HTTP 客户端构造一个数据源适配器。
type ProviderFactory func(http HTTPClient) Provider

type registration struct {
	id       ProviderID
	priority int // 越小越靠前(默认优先级顺序)
	factory  ProviderFactory
}

var (
	registryMu sync.Mutex
	registry   []registration
)

// RegisterProvider 注册一个数据源。同一 id 重复注册会覆盖旧的。
// priority 决定默认优先级(越小越靠前);运行时路由还会按健康度动态重排。
func RegisterProvider(id ProviderID, priority int, factory ProviderFactory) {
	registryMu.Lock()
	defer registryMu.Unlock()
	for i := range registry {
		if registry[i].id == id {
			registry[i] = registration{id, priority, factory}
			return
		}
	}
	registry = append(registry, registration{id, priority, factory})
}

// BuildProviders 按优先级构造全部已注册的数据源。
func BuildProviders(http HTTPClient) []Provider {
	registryMu.Lock()
	regs := append([]registration(nil), registry...)
	registryMu.Unlock()
	sort.SliceStable(regs, func(i, j int) bool { return regs[i].priority < regs[j].priority })
	out := make([]Provider, 0, len(regs))
	for _, r := range regs {
		out = append(out, r.factory(http))
	}
	return out
}

// RegisteredProviders 已注册的数据源标识(按优先级)。
func RegisteredProviders() []ProviderID {
	registryMu.Lock()
	regs := append([]registration(nil), registry...)
	registryMu.Unlock()
	sort.SliceStable(regs, func(i, j int) bool { return regs[i].priority < regs[j].priority })
	ids := make([]ProviderID, 0, len(regs))
	for _, r := range regs {
		ids = append(ids, r.id)
	}
	return ids
}

// 内置数据源:腾讯 + 新浪(A 股主力),雅虎 / TradingView(外盘、期货兜底)。
func init() {
	RegisterProvider(ProviderTencent, 10, func(h HTTPClient) Provider { return NewTencentProvider(h) })
	RegisterProvider(ProviderSina, 20, func(h HTTPClient) Provider { return NewSinaProvider(h) })
	RegisterProvider(ProviderThs, 25, func(h HTTPClient) Provider { return NewThsProvider(h) })
	RegisterProvider(ProviderYahoo, 30, func(h HTTPClient) Provider { return NewYahooProvider(h) })
	RegisterProvider(ProviderTradingView, 40, func(h HTTPClient) Provider { return NewTradingViewProvider(h) })
}
