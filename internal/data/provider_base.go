package data

import "context"

// UnsupportedProvider 是 Provider 的「全部不支持」默认实现。
// 新数据源内嵌它,只覆盖自己支持的方法即可:
//
//	type FooProvider struct {
//		UnsupportedProvider
//		http HTTPClient
//	}
//	func (p *FooProvider) FetchQuotes(ctx context.Context, syms []Symbol) ([]Quote, error) { ... }
//
// 注意:内嵌后仍需自己实现 ID / Capabilities / CanServe。
type UnsupportedProvider struct{}

func (UnsupportedProvider) FetchQuotes(context.Context, []Symbol) ([]Quote, error) {
	return nil, ErrUnsupported
}

func (UnsupportedProvider) FetchMinute(context.Context, Symbol) (MinuteSeries, error) {
	return MinuteSeries{}, ErrUnsupported
}

func (UnsupportedProvider) FetchKLine(context.Context, Symbol, KLinePeriod) (KLineSeries, error) {
	return KLineSeries{}, ErrUnsupported
}

func (UnsupportedProvider) Search(context.Context, string) ([]SearchResult, error) {
	return nil, ErrUnsupported
}

func (UnsupportedProvider) SearchFutures(context.Context, string) ([]SearchResult, error) {
	return nil, ErrUnsupported
}
