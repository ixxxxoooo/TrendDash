package data

import (
	"context"
	"errors"
	"time"
)

// RetryHTTPClient 给任意 HTTPClient 加上重试:
// 只重试「可能是瞬时故障」的情况 —— 网络错误、HTTP 5xx / 429、空响应;
// 4xx(参数错误、被拒绝)重试没有意义,直接返回。退避期间尊重 ctx 取消。
type RetryHTTPClient struct {
	Inner    HTTPClient
	Attempts int           // 总尝试次数(含首次),<=0 时取 2
	Backoff  time.Duration // 首次重试前等待,之后每次翻倍;<=0 时取 150ms
}

// NewRetryHTTPClient 包装 inner,默认总共尝试 2 次、退避 150ms。
func NewRetryHTTPClient(inner HTTPClient) *RetryHTTPClient {
	return &RetryHTTPClient{Inner: inner, Attempts: 2, Backoff: 150 * time.Millisecond}
}

// Get 实现 HTTPClient。
func (c *RetryHTTPClient) Get(ctx context.Context, url string, headers map[string]string) ([]byte, error) {
	attempts, backoff := c.Attempts, c.Backoff
	if attempts <= 0 {
		attempts = 2
	}
	if backoff <= 0 {
		backoff = 150 * time.Millisecond
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		body, err := c.Inner.Get(ctx, url, headers)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retryable(ctx, err) || i == attempts-1 {
			break
		}
		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			return nil, lastErr
		}
		backoff *= 2
	}
	return nil, lastErr
}

// retryable 判断一次失败是否值得重试。
func retryable(ctx context.Context, err error) bool {
	if ctx.Err() != nil || errors.Is(err, context.Canceled) {
		return false // 调用方已经取消 / 超时,重试没有意义
	}
	var st *HTTPStatusError
	if errors.As(err, &st) {
		return st.Code >= 500 || st.Code == 429
	}
	if errors.Is(err, ErrEmptyResponse) {
		return true
	}
	return true // 其余视为网络层错误(连接重置、超时、DNS 等)
}
