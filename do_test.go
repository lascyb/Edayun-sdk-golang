package edayun

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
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

	c, err := NewClient("tok", "key", "secret", WithBaseURL(srv.URL))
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
