package data

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"

// NetHTTPClient 基于 net/http 的 HTTPClient 实现:单次超时、无缓存、无 Cookie、可取消。
type NetHTTPClient struct {
	client *http.Client
}

// NewNetHTTPClient 构造 HTTP 客户端。
//
// 参数 timeout: 单次请求超时;为 0 时使用 3 秒。
func NewNetHTTPClient(timeout time.Duration) *NetHTTPClient {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DisableKeepAlives = false
	return &NetHTTPClient{
		client: &http.Client{
			Timeout:   timeout,
			Transport: tr,
		},
	}
}

// Get 发送 GET 请求并返回响应体。
func (c *NetHTTPClient) Get(ctx context.Context, rawURL string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Accept", "*/*")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPStatusError{Code: resp.StatusCode}
	}
	if len(body) == 0 {
		return nil, ErrEmptyResponse
	}
	return body, nil
}

// sinaReferer 新浪接口必需的 Referer 头。
var sinaReferer = map[string]string{"Referer": "https://finance.sina.com.cn"}

// tradingViewOrigin TradingView 接口 Origin 头。
var tradingViewOrigin = map[string]string{"Origin": "https://cn.tradingview.com"}

func trimPayloadQuotes(s string) string {
	return strings.Trim(s, "\" ")
}
