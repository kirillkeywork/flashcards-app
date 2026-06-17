package middleware

import (
	"math"
	"net"
	"net/http"
	"sync"
	"time"

	platformports "github.com/flashcards-app/backend/platform/ports"
)

// RateLimiter is a thread-safe, per-key token-bucket limiter. It backs the
// abuse-case mitigation in spec §6.1 (rate-limit creation per account per
// minute) and the 429 RateLimited responses advertised in the OpenAPI contract.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rate    float64 // tokens refilled per second
	burst   float64 // maximum tokens a bucket can hold
	now     func() time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewRateLimiter builds a limiter allowing perMinute sustained requests per key
// with an initial burst capacity.
func NewRateLimiter(perMinute, burst int) *RateLimiter {
	return &RateLimiter{
		buckets: map[string]*bucket{},
		rate:    float64(perMinute) / 60.0,
		burst:   float64(burst),
		now:     time.Now,
	}
}

// SetClock overrides the time source (tests only).
func (rl *RateLimiter) SetClock(now func() time.Time) { rl.now = now }

// Allow consumes one token for key, reporting whether the request may proceed.
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	b, ok := rl.buckets[key]
	if !ok {
		rl.buckets[key] = &bucket{tokens: rl.burst - 1, last: now}
		return true
	}
	// Refill proportional to elapsed time, capped at the burst.
	b.tokens = math.Min(rl.burst, b.tokens+now.Sub(b.last).Seconds()*rl.rate)
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

// RateLimit returns middleware that limits requests keyed by keyFn, writing the
// contract's 429 envelope when the per-key budget is exhausted.
func RateLimit(rl *RateLimiter, keyFn func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !rl.Allow(keyFn(r)) {
				platformports.WriteError(w, http.StatusTooManyRequests,
					"rate_limit.exceeded", "Too many requests. Please slow down.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// KeyByAccount keys the limiter on the authenticated learner. It must be applied
// inside BearerAuth so the learner ID is already in the context.
func KeyByAccount(r *http.Request) string {
	if id, ok := platformports.LearnerIDFromContext(r.Context()); ok {
		return "acct:" + id.String()
	}
	return "acct:anonymous"
}

// KeyByIP keys the limiter on the client IP for public (pre-auth) endpoints.
func KeyByIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return "ip:" + host
}
