package httpapi

import (
	"net/http"
	"net/http/httptest"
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
	if allowed, _ := limiter.allow("192.0.2.2:1000"); !allowed {
		t.Fatal("new client should be allowed after expired entry is reclaimed")
	}
	if len(limiter.attempts) != 1 {
		t.Fatalf("tracked clients = %d, want 1", len(limiter.attempts))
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
