package ratelimit

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestParsePolicy(t *testing.T) {
	p, err := ParsePolicy("login", " 10/1m ")
	if err != nil {
		t.Fatalf("ParsePolicy: %v", err)
	}
	if p.Name != "login" || p.Rate != 10 || p.Period != time.Minute || p.Burst != 10 {
		t.Errorf("unexpected policy %+v", p)
	}

	for _, bad := range []string{"", "10", "x/1m", "0/1m", "-1/1m", "10/abc", "10/0s"} {
		if _, err := ParsePolicy("login", bad); err == nil {
			t.Errorf("ParsePolicy(%q) must fail", bad)
		}
	}
}

// countingStore allows the first `allow` requests per key, then denies.
type countingStore struct {
	allow int
	err   error
	seen  map[string]int
}

func (s *countingStore) Allow(_ context.Context, key string, p Policy) (Decision, error) {
	if s.err != nil {
		return Decision{}, s.err
	}
	s.seen[key]++
	remaining := s.allow - s.seen[key]
	if remaining < 0 {
		return Decision{Allowed: false, Limit: p.Rate, RetryAfter: 1500 * time.Millisecond, ResetAfter: 30 * time.Second}, nil
	}
	return Decision{Allowed: true, Limit: p.Rate, Remaining: remaining, ResetAfter: 30 * time.Second}, nil
}

func newRouter(store Store, p Policy) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	l := NewLimiter(store, slog.New(slog.NewTextHandler(io.Discard, nil)))
	r.POST("/login", l.Limit(p, ByIP), func(c *gin.Context) { c.Status(http.StatusOK) })
	return r
}

func send(r *gin.Engine, ip string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = ip + ":12345"
	r.ServeHTTP(w, req)
	return w
}

func TestMiddlewareLimitsPerClient(t *testing.T) {
	store := &countingStore{allow: 2, seen: map[string]int{}}
	r := newRouter(store, Policy{Name: "login", Rate: 2, Period: time.Minute, Burst: 2})

	for i := range 2 {
		if w := send(r, "10.0.0.1"); w.Code != http.StatusOK {
			t.Fatalf("request %d: status %d, want 200", i+1, w.Code)
		}
	}

	w := send(r, "10.0.0.1")
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("third request: status %d, want 429", w.Code)
	}
	if w.Header().Get("Retry-After") != "2" {
		t.Errorf("Retry-After = %q, want 2 (rounded up)", w.Header().Get("Retry-After"))
	}
	if w.Header().Get("RateLimit-Limit") != "2" || w.Header().Get("RateLimit-Remaining") != "0" {
		t.Errorf("unexpected rate limit headers %v", w.Header())
	}

	if w := send(r, "10.0.0.2"); w.Code != http.StatusOK {
		t.Errorf("another client must have its own budget, got %d", w.Code)
	}
	if _, ok := store.seen["login:ip:10.0.0.1"]; !ok {
		t.Errorf("key must be scoped by policy and client, got %v", store.seen)
	}
}

func TestMiddlewareFailsOpen(t *testing.T) {
	r := newRouter(&countingStore{err: errors.New("redis down")}, Policy{Name: "login", Rate: 1, Period: time.Minute, Burst: 1})

	for range 3 {
		if w := send(r, "10.0.0.1"); w.Code != http.StatusOK {
			t.Fatalf("store errors must not block requests, got %d", w.Code)
		}
	}
}
