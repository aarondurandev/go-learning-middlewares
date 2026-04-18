package ratelimiter

import (
	"net/http"
	"sync"
	"time"
)

// RateLimiter tracks request counts within a sliding time window.
type RateLimiter struct {
	lock      sync.Mutex
	count     int
	limit     int
	window    time.Duration
	lastReset time.Time
}

// NewRateLimiter creates a new RateLimiter with the given request limit and window duration.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:     limit,
		window:    window,
		lastReset: time.Now(),
	}
}

// Middleware rejects requests with 429 Too Many Requests once the limit is exceeded within the window.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rl.lock.Lock()
		defer rl.lock.Unlock()
		if time.Since(rl.lastReset) > rl.window {
			rl.count = 0
			rl.lastReset = time.Now()
		}
		rl.count++
		if rl.count > rl.limit {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
