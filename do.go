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
	"time"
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
// 在 DoRaw 内完成读 body，并对网络错误 / 429 / 5xx 重试（每次重签）。
func (c *Client) DoRaw(ctx context.Context, path string, body []byte) ([]byte, error) {
	c.mu.RLock()
	accessToken := c.accessToken
	appKey := c.appKey
	appSecret := c.appSecret
	baseURL := c.baseURL
	httpClient := c.httpClient
	userAgent := c.userAgent
	maxRL := c.maxRateLimitRetries
	maxNet := c.maxNetworkRetries
	now := c.now
	c.mu.RUnlock()

	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if body == nil {
		body = []byte("{}")
	}

	rateLimitAttempts := 0
	networkAttempts := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("edayun: context done: %w", err)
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
			if networkAttempts >= maxNet {
				return nil, fmt.Errorf("edayun: network error after %d retries: %w", networkAttempts, err)
			}
			networkAttempts++
			if err := sleepCancelable(ctx, exponentialBackoff(networkAttempts, time.Minute)); err != nil {
				return nil, fmt.Errorf("edayun: context done: %w", err)
			}
			continue
		}
		raw, readErr := io.ReadAll(httpResp.Body)
		_ = httpResp.Body.Close()
		if readErr != nil {
			if networkAttempts >= maxNet {
				return nil, fmt.Errorf("edayun: read response: %w", readErr)
			}
			networkAttempts++
			if err := sleepCancelable(ctx, exponentialBackoff(networkAttempts, time.Minute)); err != nil {
				return nil, fmt.Errorf("edayun: context done: %w", err)
			}
			continue
		}

		switch {
		case httpResp.StatusCode >= 200 && httpResp.StatusCode < 300:
			return raw, nil
		case httpResp.StatusCode == http.StatusTooManyRequests || httpResp.StatusCode >= 500:
			if rateLimitAttempts >= maxRL {
				return nil, &APIError{StatusCode: httpResp.StatusCode, Body: raw}
			}
			wait := waitRetryAfter(httpResp.Header.Get("Retry-After"), rateLimitAttempts)
			rateLimitAttempts++
			if err := sleepCancelable(ctx, wait); err != nil {
				return nil, fmt.Errorf("edayun: context done: %w", err)
			}
			continue
		default:
			return nil, &APIError{StatusCode: httpResp.StatusCode, Body: raw}
		}
	}
}

func sleepCancelable(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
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
