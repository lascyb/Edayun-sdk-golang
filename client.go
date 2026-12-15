// Package edayun 是易达云 OpenAPI 的 Go 基础 SDK。
//
// 本包只封装鉴权头、签名、BaseURL 与 Do/DoRaw；各业务接口 path 与字段由调用方按官方文档自行组织。
package edayun

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// BaseURLProd 生产环境。
	BaseURLProd = "https://saas.edayun.cn/saas-service/openapi/microService"
	// BaseURLSandbox 测试环境。
	BaseURLSandbox = "https://test.omniselling.com.cn/saas-service/openapi/microService"

	defaultUserAgent = "edayun-sdk-golang"
	defaultTimeout   = 5 * time.Minute
)

// Client 易达云 OpenAPI 客户端，可并发使用。
type Client struct {
	mu sync.RWMutex

	accessToken         string
	appKey              string
	appSecret           string
	baseURL             string
	httpClient          *http.Client
	userAgent           string
	maxRateLimitRetries int
	maxNetworkRetries   int
	now                 func() time.Time
}

// NewClient 创建客户端。accessToken 可为 "Bearer xxx" 或裸 token（自动补 Bearer）。
func NewClient(accessToken, appKey, appSecret string, opts ...Option) (*Client, error) {
	if accessToken == "" || appKey == "" || appSecret == "" {
		return nil, ErrMissingCredential
	}
	c := &Client{
		accessToken:         normalizeToken(accessToken),
		appKey:              appKey,
		appSecret:           appSecret,
		baseURL:             BaseURLProd,
		httpClient:          &http.Client{Timeout: defaultTimeout},
		userAgent:           defaultUserAgent,
		maxRateLimitRetries: 5,
		maxNetworkRetries:   5,
		now:                 time.Now,
	}
	for _, opt := range opts {
		opt(c)
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	if c.baseURL == "" {
		return nil, fmt.Errorf("edayun: base url is empty")
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: defaultTimeout}
	}
	return c, nil
}

func normalizeToken(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return token
	}
	if strings.HasPrefix(strings.ToLower(token), "bearer ") {
		return token
	}
	return "Bearer " + token
}
