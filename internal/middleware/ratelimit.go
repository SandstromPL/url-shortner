package middleware

import (
	"net/http"
	"strings"
	"time"

	"scaleurl/internal/cache"
)

// RateLimit limits link-creation requests to 10 per minute per IP.
// Uses the Redis-backed AllowRequest helper in the cache package.
func RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := realIP(r)

		allowed, err := cache.AllowRequest(r.Context(), ip, 10, time.Minute)
		if err != nil {
			// If Redis is down, fail-open (allow the request) to avoid outage
			next.ServeHTTP(w, r)
			return
		}

		if !allowed {
			http.Error(w, "rate limit exceeded — try again in a minute", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// realIP extracts the real client IP, respecting X-Forwarded-For from proxies.
func realIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.Split(xff, ",")[0]
	}
	// Strip port from RemoteAddr
	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}
	return ip
}
