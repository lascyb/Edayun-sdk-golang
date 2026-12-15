package edayun

import (
	"net/http"
	"time"
)

// Option 配置 Client。
type Option func(*Client)

// WithBaseURL 设置网关地址，如 BaseURLProd、BaseURLSandbox。
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = baseURL }
}

// WithHTTPClient 替换底层 http.Client。传 nil 时忽略。
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithTimeout 设置单次请求超时。
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		hc := *c.httpClient
		hc.Timeout = d
		c.httpClient = &hc
	}
}

// WithUserAgent 设置 User-Agent。
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// WithMaxRateLimitRetries 设置 HTTP 429/5xx 最大重试次数，默认 5。
func WithMaxRateLimitRetries(n int) Option {
	return func(c *Client) {
		if n >= 0 {
			c.maxRateLimitRetries = n
		}
	}
}

// WithMaxNetworkRetries 设置网络错误最大重试次数，默认 5。
func WithMaxNetworkRetries(n int) Option {
	return func(c *Client) {
		if n >= 0 {
			c.maxNetworkRetries = n
		}
	}
}
