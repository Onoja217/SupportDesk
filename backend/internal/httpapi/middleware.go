package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	requestIDHeader       = "X-Request-ID"
	loginRateLimit        = 10
	loginRateLimitWindow  = time.Minute
	loginRateLimitEntries = 10000
)

func requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var id [16]byte
		if _, err := rand.Read(id[:]); err != nil {
			slog.Error("generate request id", "error", err)
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		requestID := hex.EncodeToString(id[:])
		c.Set("request_id", requestID)
		c.Header(requestIDHeader, requestID)
		c.Next()
	}
}

func accessLogMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()
		logger.Info("http request",
			"request_id", c.GetString("request_id"),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(started).Milliseconds(),
			"client_ip", c.ClientIP(),
		)
	}
}

type loginAttemptWindow struct {
	started time.Time
	count   int
}

type loginRateLimiter struct {
	mu             sync.Mutex
	attempts       map[string]loginAttemptWindow
	limit          int
	window         time.Duration
	maxEntries     int
	cleanupCounter uint64
	now            func() time.Time
}

func newLoginRateLimiter(limit int, window time.Duration, maxEntries int, now func() time.Time) *loginRateLimiter {
	if limit < 1 {
		limit = loginRateLimit
	}
	if window <= 0 {
		window = loginRateLimitWindow
	}
	if maxEntries < 1 {
		maxEntries = loginRateLimitEntries
	}
	if now == nil {
		now = time.Now
	}
	return &loginRateLimiter{
		attempts:   make(map[string]loginAttemptWindow),
		limit:      limit,
		window:     window,
		maxEntries: maxEntries,
		now:        now,
	}
}

// allow uses RemoteAddr rather than forwarded headers. Forwarded client IPs are
// untrusted unless the deployment explicitly configures and validates its proxy chain.
func (l *loginRateLimiter) allow(remoteAddr string) (bool, time.Duration) {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil || host == "" {
		host = remoteAddr
	}
	if host == "" {
		host = "unknown"
	}

	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	l.cleanupCounter++
	if l.cleanupCounter%64 == 0 || len(l.attempts) >= l.maxEntries {
		for key, entry := range l.attempts {
			if now.Sub(entry.started) >= l.window || now.Before(entry.started) {
				delete(l.attempts, key)
			}
		}
	}

	entry, exists := l.attempts[host]
	if exists && (now.Sub(entry.started) >= l.window || now.Before(entry.started)) {
		delete(l.attempts, host)
		exists = false
	}
	if !exists {
		// Fail closed at capacity rather than allowing attacker-controlled IP
		// churn to grow memory without bound.
		if len(l.attempts) >= l.maxEntries {
			return false, time.Second
		}
		l.attempts[host] = loginAttemptWindow{started: now, count: 1}
		return true, 0
	}
	if entry.count >= l.limit {
		retryAfter := l.window - now.Sub(entry.started)
		if retryAfter < time.Second {
			retryAfter = time.Second
		}
		return false, retryAfter
	}
	entry.count++
	l.attempts[host] = entry
	return true, 0
}

func loginRateLimitMiddleware(limiter *loginRateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": gin.H{"code": "login_protection_unavailable", "message": "login is temporarily unavailable"},
			})
			return
		}
		allowed, retryAfter := limiter.allow(c.Request.RemoteAddr)
		if !allowed {
			seconds := int(retryAfter.Round(time.Second) / time.Second)
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{"code": "rate_limited", "message": "too many login attempts; try again later"},
			})
			return
		}
		c.Next()
	}
}
