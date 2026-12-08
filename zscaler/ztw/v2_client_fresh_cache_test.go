package ztw

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zscaler/zscaler-sdk-go/v3/cache"
	"github.com/zscaler/zscaler-sdk-go/v3/logger"
)

// Same behaviour as the OneAPI client (TestExecuteRequest_FreshCacheSkipsLookup):
// a read made with cache.ContextWithFreshCache reaches the API even when the
// response is cached, and caches what it gets. Other reads keep using the cache.
func TestLegacyDo_FreshCacheSkipsLookup(t *testing.T) {
	const item = "/api/v1/item/1"
	var gets int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != item {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if atomic.AddInt32(&gets, 1) == 1 {
			_, _ = w.Write([]byte(`{"status":"before"}`))
		} else {
			_, _ = w.Write([]byte(`{"status":"after"}`))
		}
	}))
	defer srv.Close()

	cch, err := cache.NewCache(10*time.Minute, 8*time.Minute, 1)
	if err != nil {
		t.Fatal(err)
	}
	c := &Client{
		session:          &Session{JSessionID: "test"},
		sessionRefreshed: time.Now(),
		sessionTimeout:   time.Hour,
		HTTPClient:       srv.Client(),
		Logger:           logger.GetDefaultLogger("ztw-fresh-cache-test: "),
		cacheEnabled:     true,
		cache:            cch,
	}
	get := func(ctx context.Context) string {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+item, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := c.do(req, time.Now(), "test")
		if err != nil {
			t.Fatalf("GET %s: %v", item, err)
		}
		body, _ := io.ReadAll(resp.Body)
		return string(body)
	}
	expect := func(body, want string, wantGets int32, msg string) {
		t.Helper()
		if !strings.Contains(body, want) {
			t.Fatalf("%s: body = %s, want %q", msg, body, want)
		}
		if n := atomic.LoadInt32(&gets); n != wantGets {
			t.Fatalf("%s: requests = %d, want %d", msg, n, wantGets)
		}
	}

	ctx := context.Background()
	expect(get(ctx), "before", 1, "first read")
	expect(get(ctx), "before", 1, "a read without the fresh-cache context must be served from cache")
	expect(get(cache.ContextWithFreshCache(ctx)), "after", 2, "a fresh read must reach the API")
	expect(get(ctx), "after", 2, "the fresh response must replace the cached one")
}
