package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAuthLimiterAllowsLimitThenBlocks(t *testing.T) {
	limiter := newAuthLimiter(2, time.Minute)
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	if ok, _ := limiter.allow("login|127.0.0.1", now); !ok { t.Fatal("first request should pass") }
	if ok, _ := limiter.allow("login|127.0.0.1", now.Add(time.Second)); !ok { t.Fatal("second request should pass") }
	if ok, retry := limiter.allow("login|127.0.0.1", now.Add(2*time.Second)); ok || retry <= 0 { t.Fatal("third request should be limited with a retry duration") }
	if ok, _ := limiter.allow("login|127.0.0.2", now.Add(2*time.Second)); !ok { t.Fatal("different client should have an independent bucket") }
	if ok, _ := limiter.allow("login|127.0.0.1", now.Add(time.Minute)); !ok { t.Fatal("request should pass after the window expires") }
}

func TestAuthRateLimitReturns429AndRetryAfter(t *testing.T) {
	calls := 0
	handler := authRateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }))
	for i := 0; i < 11; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.RemoteAddr = "192.0.2.10:1234"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if i < 10 && rec.Code != http.StatusNoContent { t.Fatalf("request %d: got %d", i+1, rec.Code) }
		if i == 10 && (rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "") { t.Fatalf("expected 429 with Retry-After, got %d", rec.Code) }
	}
	if calls != 10 { t.Fatalf("expected 10 downstream calls, got %d", calls) }
}

func TestSecurityHeaders(t *testing.T) {
	handler := securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	for key, want := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options": "DENY",
		"Referrer-Policy": "no-referrer",
		"Cache-Control": "no-store",
	} {
		if got := rec.Header().Get(key); got != want { t.Errorf("%s: got %q, want %q", key, got, want) }
	}
}
