package httpapi

import (
	"container/list"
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
	loginCleanupBatch     = 64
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

type loginRateLimitEntry struct {
	host    string
	attempt loginAttemptWindow
}

type loginRateLimiter struct {
	mu             sync.Mutex
	attempts       map[string]*list.Element
	expiryOrder    *list.List
	limit          int
	window         time.Duration
	maxEntries     int
	cleanupCounter uint64
	cleanupPending bool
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
		attempts:    make(map[string]*list.Element),
		expiryOrder: list.New(),
		limit:       limit,
		window:      window,
		maxEntries:  maxEntries,
		now:         now,
	}
}

// cleanupExpired removes at most budget entries from the oldest end of the
// insertion-ordered list. It avoids scanning the entire client map under load.
func (l *loginRateLimiter) cleanupExpired(now time.Time, budget int) bool {
	for scanned := 0; scanned < budget; scanned++ {
		element := l.expiryOrder.Front()
		if element == nil {
			return false
		}
		entry := element.Value.(loginRateLimitEntry)
		if now.Sub(entry.attempt.started) < l.window {
			return false
		}
		delete(l.attempts, entry.host)
		l.expiryOrder.Remove(element)
	}
	front := l.expiryOrder.Front()
	if front == nil {
		return false
	}
	entry := front.Value.(loginRateLimitEntry)
	return now.Sub(entry.attempt.started) >= l.window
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
	// Run a small expiry batch periodically. When the table is full, run the
	// same bounded batch more frequently, but never on every request.
	if l.cleanupCounter%64 == 0 || ((len(l.attempts) >= l.maxEntries || l.cleanupPending) && l.cleanupCounter%8 == 0) {
		l.cleanupPending = l.cleanupExpired(now, loginCleanupBatch)
	}

	element, exists := l.attempts[host]
	if exists {
		entry := element.Value.(loginRateLimitEntry)
		if now.Sub(entry.attempt.started) >= l.window || now.Before(entry.attempt.started) {
			delete(l.attempts, host)
			l.expiryOrder.Remove(element)
			exists = false
		} else if entry.attempt.count >= l.limit {
			retryAfter := l.window - now.Sub(entry.attempt.started)
			if retryAfter < time.Second {
				retryAfter = time.Second
			}
			return false, retryAfter
		} else {
			entry.attempt.count++
			element.Value = entry
			return true, 0
		}
	}

	// Fail closed at capacity rather than allowing attacker-controlled IP
	// churn to grow memory without bound.
	if len(l.attempts) >= l.maxEntries {
		return false, time.Second
	}
	entry := loginRateLimitEntry{
		host:    host,
		attempt: loginAttemptWindow{started: now, count: 1},
	}
	l.attempts[host] = l.expiryOrder.PushBack(entry)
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
