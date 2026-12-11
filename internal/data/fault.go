package data

import (
	"context"
	"os"
	"strings"
)

// 环境变量 TRENDDASH_FAULT_SOURCES:逗号分隔的数据源 ID(如 tencent,sina),
// 使对应 Provider 的所有请求恒定失败(HTTP 503),用于端到端验证故障转移与熔断。
// 生产环境不应设置该变量。

type faultInjectedProvider struct {
	base Provider
}

func (f faultInjectedProvider) ID() ProviderID { return f.base.ID() }

func (f faultInjectedProvider) Capabilities() map[Capability]bool { return f.base.Capabilities() }

func (f faultInjectedProvider) CanServe(c Capability, sym *Symbol) bool {
	return f.base.CanServe(c, sym)
}

func (f faultInjectedProvider) FetchQuotes(context.Context, []Symbol) ([]Quote, error) {
	return nil, &HTTPStatusError{Code: 503}
}

func (f faultInjectedProvider) FetchMinute(context.Context, Symbol) (MinuteSeries, error) {
	return MinuteSeries{}, &HTTPStatusError{Code: 503}
}

func (f faultInjectedProvider) FetchKLine(context.Context, Symbol, KLinePeriod) (KLineSeries, error) {
	return KLineSeries{}, &HTTPStatusError{Code: 503}
}

func (f faultInjectedProvider) Search(context.Context, string) ([]SearchResult, error) {
	return nil, &HTTPStatusError{Code: 503}
}

func (f faultInjectedProvider) SearchFutures(context.Context, string) ([]SearchResult, error) {
	return nil, &HTTPStatusError{Code: 503}
}

// faultSourcesFromEnv 解析 TRENDDASH_FAULT_SOURCES。
func faultSourcesFromEnv() map[ProviderID]bool {
	raw := os.Getenv("TRENDDASH_FAULT_SOURCES")
	if raw == "" {
		return nil
	}
	out := make(map[ProviderID]bool)
	for _, part := range strings.Split(raw, ",") {
		id := ProviderID(strings.TrimSpace(part))
		if id != "" {
			out[id] = true
		}
	}
	return out
}

// applyFaultInjection 对需要注入故障的数据源做包装。
func applyFaultInjection(providers []Provider) []Provider {
	failing := faultSourcesFromEnv()
	if len(failing) == 0 {
		return providers
	}
	out := make([]Provider, len(providers))
	for i, p := range providers {
		if failing[p.ID()] {
			out[i] = faultInjectedProvider{base: p}
		} else {
			out[i] = p
		}
	}
	return out
}
