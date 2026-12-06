package httpapi

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type rateWindow struct {
	start time.Time
	count int
}

type authLimiter struct {
	mu sync.Mutex
	windows map[string]rateWindow
	lastSweep time.Time
	limit int
	window time.Duration
}

func newAuthLimiter(limit int, window time.Duration) *authLimiter {
	return &authLimiter{windows: make(map[string]rateWindow), limit: limit, window: window}
}

func (l *authLimiter) allow(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.lastSweep.IsZero() || now.Sub(l.lastSweep) >= 5*time.Minute {
		for k, v := range l.windows {
			if now.Sub(v.start) >= l.window {
				delete(l.windows, k)
			}
		}
		l.lastSweep = now
	}

	v := l.windows[key]
	if v.start.IsZero() || now.Sub(v.start) >= l.window {
		v = rateWindow{start: now}
	}
	if v.count >= l.limit {
		retry := l.window - now.Sub(v.start)
		if retry < time.Second {
			retry = time.Second
		}
		l.windows[key] = v
		return false, retry
	}
	v.count++
	l.windows[key] = v
	return true, 0
}

func authRateLimit(next http.Handler) http.Handler {
	limiter := newAuthLimiter(10, time.Minute)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && (r.URL.Path == "/api/v1/auth/login" || r.URL.Path == "/api/v1/auth/register") {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil || strings.TrimSpace(host) == "" {
				host = strings.TrimSpace(r.RemoteAddr)
			}
			if host == "" {
				host = "unknown"
			}
			allowed, retry := limiter.allow(r.URL.Path+"|"+host, time.Now())
			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(max(1, int(retry.Seconds()))))
				fail(w, http.StatusTooManyRequests, "too many authentication attempts; try again shortly")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
