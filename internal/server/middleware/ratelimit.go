package middleware

import (
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	rate       float64 // tokens per second
	capacity   float64 // max tokens in the bucket
	currTokens float64
	lastUpdate time.Time
	mu         sync.Mutex
}

func NewRateLimiter(rate int) *RateLimiter {
	return &RateLimiter{
		rate:       float64(rate),
		capacity:   float64(rate),
		currTokens: float64(rate), // start full
		lastUpdate: time.Now(),
	}
}

func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.lastUpdate).Seconds()

	// refill tokens
	rl.currTokens += elapsed * rl.rate
	if rl.currTokens > rl.capacity {
		rl.currTokens = rl.capacity
	}
	rl.lastUpdate = now

	if rl.currTokens >= 1.0 {
		rl.currTokens -= 1.0
		return true
	}

	return false
}

func RateLimitMiddleware(limit int) func(http.Handler) http.Handler {
	limiter := NewRateLimiter(limit)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.Allow() {
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
