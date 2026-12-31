package edayun

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestDoRawSendsOnce(t *testing.T) {
	for _, status := range []int{403, 429, 500} {
		var hits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			w.WriteHeader(status)
			_, _ = w.Write([]byte("busy"))
		}))
		c, err := NewClient("t", "k", "s", WithBaseURL(srv.URL))
		if err != nil {
			t.Fatal(err)
		}
		_, err = c.DoRaw(context.Background(), "/x", []byte(`{}`))
		srv.Close()
		var ae *APIError
		if !errors.As(err, &ae) || ae.StatusCode != status || string(ae.Body) != "busy" || hits.Load() != 1 {
			t.Errorf("status %d: err=%v hits=%d", status, err, hits.Load())
		}
		if _, err = c.DoRaw(context.Background(), "/x", []byte(`{}`)); !errors.Is(err, ErrTransport) {
			t.Errorf("want ErrTransport, got %v", err)
		}
	}
}
