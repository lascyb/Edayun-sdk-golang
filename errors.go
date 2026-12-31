package edayun

import (
	"errors"
	"fmt"
)

var (
	// ErrMissingCredential AccessToken / AppKey / AppSecret 为空。
	ErrMissingCredential = errors.New("edayun: accessToken, appKey and appSecret are required")
	// ErrTransport 发送请求或读取响应失败，可用 errors.Is 判断。
	ErrTransport = errors.New("edayun: transport error")
)

// APIError 网关返回非 2xx 状态码。
type APIError struct {
	StatusCode int
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("edayun: http status %d: %s", e.StatusCode, e.Body)
}

// BizError 业务应答失败（code 存在且不为 200）。
type BizError struct {
	Code    int
	Message string
	Body    []byte
}

func (e *BizError) Error() string {
	return fmt.Sprintf("edayun: code %d: %s", e.Code, e.Message)
}
