package edayun

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestDoSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" || r.Header.Get("appKey") == "" || r.Header.Get("sign") == "" {
			t.Errorf("missing auth headers")
		}
		if r.URL.Path != "/webApi/order/v1/listOrderPage" {
			t.Errorf("path %s", r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"code":200,"msg":"ok","rows":[]}`)
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient("tok", "key", "secret", WithBaseURL(srv.URL), WithMaxNetworkRetries(0), WithMaxRateLimitRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	var resp map[string]any
	if err := c.Do(context.Background(), "/webApi/order/v1/listOrderPage", map[string]any{"pageNum": 1}, &resp); err != nil {
		t.Fatal(err)
	}
	if int(resp["code"].(float64)) != 200 {
		t.Fatalf("%#v", resp)
	}
}

func TestDoRetries429(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n <= 2 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"code":429}`)
			return
		}
		_, _ = io.WriteString(w, `{"code":200}`)
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient("tok", "key", "secret", WithBaseURL(srv.URL), WithMaxNetworkRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := c.DoRaw(context.Background(), "/x", []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"code":200}` || hits.Load() != 3 {
		t.Fatalf("raw=%s hits=%d", raw, hits.Load())
	}
}
