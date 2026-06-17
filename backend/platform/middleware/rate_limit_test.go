package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/flashcards-app/backend/platform/middleware"
)

func TestRateLimiter_AllowsBurstThenBlocks(t *testing.T) {
	rl := middleware.NewRateLimiter(60, 3) // 1 token/sec, burst 3
	base := time.Now()
	rl.SetClock(func() time.Time { return base })

	for i := 0; i < 3; i++ {
		if !rl.Allow("k") {
			t.Fatalf("request %d within the burst should be allowed", i)
		}
	}
	if rl.Allow("k") {
		t.Fatal("request beyond the burst should be blocked")
	}
}

func TestRateLimiter_RefillsOverTime(t *testing.T) {
	rl := middleware.NewRateLimiter(60, 1) // 1 token/sec, burst 1
	now := time.Now()
	rl.SetClock(func() time.Time { return now })

	if !rl.Allow("k") {
		t.Fatal("first request should be allowed")
	}
	if rl.Allow("k") {
		t.Fatal("second immediate request should be blocked")
	}
	now = now.Add(time.Second)
	if !rl.Allow("k") {
		t.Fatal("a token should have refilled after one second")
	}
}

func TestRateLimiter_PerKeyIsolation(t *testing.T) {
	rl := middleware.NewRateLimiter(60, 1)
	if !rl.Allow("account-a") {
		t.Fatal("account-a should be allowed")
	}
	if !rl.Allow("account-b") {
		t.Fatal("account-b has its own bucket and should be allowed")
	}
}

func TestRateLimit_Middleware_Returns429WithContractCode(t *testing.T) {
	rl := middleware.NewRateLimiter(60, 1)
	called := 0
	h := middleware.RateLimit(rl, func(r *http.Request) string { return "k" })(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called++
			w.WriteHeader(http.StatusOK)
		}))

	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest(http.MethodPost, "/x", nil))
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/x", nil))

	if rec1.Code != http.StatusOK {
		t.Fatalf("first request should pass, got %d", rec1.Code)
	}
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("second request should be 429, got %d", rec2.Code)
	}
	if called != 1 {
		t.Fatalf("the wrapped handler should run only for the allowed request, ran %d", called)
	}
	if !strings.Contains(rec2.Body.String(), "rate_limit.exceeded") {
		t.Fatalf("429 body should carry the contract code rate_limit.exceeded, got %s", rec2.Body.String())
	}
}

func TestKeyByAccount_FallsBackWhenUnauthenticated(t *testing.T) {
	// No learner in context → a stable anonymous key (does not panic).
	r := httptest.NewRequest(http.MethodPost, "/x", nil)
	if got := middleware.KeyByAccount(r); got == "" {
		t.Fatal("KeyByAccount must return a non-empty key even without an authenticated learner")
	}
}
