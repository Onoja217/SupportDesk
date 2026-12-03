package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestLoginRateLimiterAllowsLimitAndBlocksNextAttempt(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	limiter := newLoginRateLimiter(2, time.Minute, 10, func() time.Time { return now })

	if allowed, _ := limiter.allow("192.0.2.10:1234"); !allowed {
		t.Fatal("first attempt should be allowed")
	}
	if allowed, _ := limiter.allow("192.0.2.10:5678"); !allowed {
		t.Fatal("second attempt from same IP should be allowed")
	}
	if allowed, retry := limiter.allow("192.0.2.10:9999"); allowed || retry != time.Minute {
		t.Fatalf("third attempt = (%v, %v), want (false, 1m)", allowed, retry)
	}

	now = now.Add(time.Minute)
	if allowed, _ := limiter.allow("192.0.2.10:1234"); !allowed {
		t.Fatal("attempt should be allowed after the window expires")
	}
}

func TestLoginRateLimiterBoundsTrackedClients(t *testing.T) {
	now := time.Now()
	limiter := newLoginRateLimiter(2, time.Minute, 1, func() time.Time { return now })
	if allowed, _ := limiter.allow("192.0.2.1:1000"); !allowed {
		t.Fatal("first client should be allowed")
	}
	if allowed, _ := limiter.allow("192.0.2.2:1000"); allowed {
		t.Fatal("new client should be rejected when the bounded map is full")
	}
	if len(limiter.attempts) != 1 {
		t.Fatalf("tracked clients = %d, want 1", len(limiter.attempts))
	}
}

func TestLoginRateLimiterReclaimsExpiredEntriesAtCapacity(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	limiter := newLoginRateLimiter(2, time.Minute, 1, func() time.Time { return now })

	if allowed, _ := limiter.allow("192.0.2.1:1000"); !allowed {
		t.Fatal("first client should be allowed")
	}

	now = now.Add(time.Minute)
	for attempt := 0; attempt < 6; attempt++ {
		if allowed, _ := limiter.allow("192.0.2.2:1000"); allowed {
			t.Fatalf("attempt %d should remain fail-closed before the scheduled cleanup", attempt+1)
		}
	}
	if allowed, _ := limiter.allow("192.0.2.2:1000"); !allowed {
		t.Fatal("new client should be allowed after the bounded expiry batch reclaims the entry")
	}
	if len(limiter.attempts) != 1 {
		t.Fatalf("tracked clients = %d, want 1", len(limiter.attempts))
	}
}

func TestLoginRateLimiterCleanupIsBoundedAtCapacity(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	const capacity = 130
	limiter := newLoginRateLimiter(2, time.Minute, capacity, func() time.Time { return now })

	for i := 0; i < capacity; i++ {
		address := "client-" + strconv.Itoa(i) + ":1234"
		if allowed, _ := limiter.allow(address); !allowed {
			t.Fatalf("client %d should be admitted below capacity", i)
		}
	}
	if len(limiter.attempts) != capacity {
		t.Fatalf("tracked clients = %d, want %d", len(limiter.attempts), capacity)
	}

	now = now.Add(time.Minute)
	for attempt := 0; attempt < 5; attempt++ {
		if allowed, _ := limiter.allow("new-client:1234"); allowed {
			t.Fatal("new client should fail closed before the scheduled cleanup batch")
		}
	}
	if allowed, _ := limiter.allow("new-client:1234"); !allowed {
		t.Fatal("new client should be admitted after one bounded cleanup batch frees capacity")
	}
	if got, want := len(limiter.attempts), capacity-loginCleanupBatch+1; got != want {
		t.Fatalf("tracked clients after one cleanup = %d, want %d", got, want)
	}

	if allowed, _ := limiter.allow("new-client:1234"); !allowed {
		t.Fatal("second attempt from the admitted client should remain within its limit")
	}
	for attempt := 0; attempt < 6; attempt++ {
		if allowed, _ := limiter.allow("new-client:1234"); allowed {
			t.Fatal("client should be rate-limited after its configured attempts")
		}
	}
	if allowed, _ := limiter.allow("new-client:1234"); allowed {
		t.Fatal("existing client should remain rate-limited while the next bounded cleanup batch runs")
	}
	if got, want := len(limiter.attempts), 3; got != want {
		t.Fatalf("tracked clients after second cleanup = %d, want %d", got, want)
	}

	for attempt := 0; attempt < 7; attempt++ {
		if allowed, _ := limiter.allow("new-client:1234"); allowed {
			t.Fatal("client should remain rate-limited before the next cleanup batch")
		}
	}
	if allowed, _ := limiter.allow("new-client:1234"); allowed {
		t.Fatal("existing client should remain rate-limited after cleanup")
	}
	if got, want := len(limiter.attempts), 1; got != want {
		t.Fatalf("tracked clients after all expired entries are reclaimed = %d, want %d", got, want)
	}
}

func TestLoginRateLimitMiddlewareReturns429AndIgnoresForwardedIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	limiter := newLoginRateLimiter(1, time.Minute, 10, time.Now)
	router := gin.New()
	calls := 0
	router.POST("/login", loginRateLimitMiddleware(limiter), func(c *gin.Context) {
		calls++
		c.Status(http.StatusNoContent)
	})

	first := httptest.NewRequest(http.MethodPost, "/login", nil)
	first.RemoteAddr = "192.0.2.5:1234"
	first.Header.Set("X-Forwarded-For", "198.51.100.1")
	firstResponse := httptest.NewRecorder()
	router.ServeHTTP(firstResponse, first)
	if firstResponse.Code != http.StatusNoContent {
		t.Fatalf("first status = %d, want 204", firstResponse.Code)
	}

	second := httptest.NewRequest(http.MethodPost, "/login", nil)
	second.RemoteAddr = "192.0.2.5:5678"
	second.Header.Set("X-Forwarded-For", "203.0.113.9")
	secondResponse := httptest.NewRecorder()
	router.ServeHTTP(secondResponse, second)
	if secondResponse.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want 429; body=%s", secondResponse.Code, secondResponse.Body)
	}
	if secondResponse.Header().Get("Retry-After") == "" {
		t.Fatal("429 response must include Retry-After")
	}
	if calls != 1 {
		t.Fatalf("login handler calls = %d, want 1", calls)
	}
}
