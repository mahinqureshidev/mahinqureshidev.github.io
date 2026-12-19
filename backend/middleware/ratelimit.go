package middleware

import (
	"net/http"
	"sync"
	"time"

	"portfolio/utils"
)

type rateLimiter struct {
	mu          sync.Mutex
	started     time.Time
	count       int
	maxRequests int
	next        http.Handler
}

// RateLimit limits requests to one route per minute, per server process.
func RateLimit(maxRequests int, next http.HandlerFunc) http.HandlerFunc {
	limiter := &rateLimiter{maxRequests: maxRequests, next: next}
	return limiter.handle
}

func (l *rateLimiter) handle(w http.ResponseWriter, r *http.Request) {
	l.mu.Lock()
	if time.Since(l.started) >= time.Minute {
		l.started = time.Now()
		l.count = 0
	}
	if l.count >= l.maxRequests {
		l.mu.Unlock()
		w.Header().Set("Retry-After", "60")
		utils.Error(w, http.StatusTooManyRequests, "Too many requests. Please try again later.")
		return
	}
	l.count++
	l.mu.Unlock()

	l.next.ServeHTTP(w, r)
}
