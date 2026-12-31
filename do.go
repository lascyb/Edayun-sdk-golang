package edayun

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// Do 调用接口。path 如 /webApi/order/v1/listOrderPage。
//
// req 为 body；resp 不为 nil 时解码完整响应。业务 code 由调用方判断（或用 CheckBiz）。
func (c *Client) Do(ctx context.Context, path string, req, resp any) error {
	body, err := marshalBody(req)
	if err != nil {
		return err
	}
	raw, err := c.DoRaw(ctx, path, body)
	if err != nil {
		return err
	}
	if resp != nil {
		if err := json.Unmarshal(raw, resp); err != nil {
			return fmt.Errorf("edayun: decode response: %w", err)
		}
	}
	return nil
}

// DoRaw 以原始 JSON body 调用接口，返回原始响应体。
func (c *Client) DoRaw(ctx context.Context, path string, body []byte) ([]byte, error) {
	c.mu.RLock()
	accessToken := c.accessToken
	appKey := c.appKey
	appSecret := c.appSecret
	baseURL := c.baseURL
	httpClient := c.httpClient
	userAgent := c.userAgent
	now := c.now
	c.mu.RUnlock()

	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if body == nil {
		body = []byte("{}")
	}

	ts := strconv.FormatInt(now().UnixMilli(), 10)
	sign, err := Sign(body, appSecret)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("edayun: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json; charset=utf-8")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", accessToken)
	httpReq.Header.Set("appKey", appKey)
	httpReq.Header.Set("timestamp", ts)
	httpReq.Header.Set("sign", sign)
	if userAgent != "" {
		httpReq.Header.Set("User-Agent", userAgent)
	}

	httpResp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("%w: send request: %w", ErrTransport, err)
	}
	defer httpResp.Body.Close()
	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: read response: %w", ErrTransport, err)
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: httpResp.StatusCode, Body: raw}
	}
	return raw, nil
}

func marshalBody(req any) ([]byte, error) {
	switch v := req.(type) {
	case nil:
		return []byte("{}"), nil
	case []byte:
		if len(v) == 0 {
			return []byte("{}"), nil
		}
		return v, nil
	case json.RawMessage:
		if len(v) == 0 {
			return []byte("{}"), nil
		}
		return v, nil
	case string:
		if v == "" {
			return []byte("{}"), nil
		}
		return []byte(v), nil
	}
	b, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("edayun: encode request: %w", err)
	}
	return b, nil
}
