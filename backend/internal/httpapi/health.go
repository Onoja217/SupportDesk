package httpapi

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ReadyCheck func() error

func NewRouter(check ReadyCheck, loggers ...*slog.Logger) *gin.Engine {
	return NewRouterWithAuth(check, nil, nil, loggers...)
}

func NewRouterWithRegistration(check ReadyCheck, registration RegistrationService, loggers ...*slog.Logger) *gin.Engine {
	return NewRouterWithAuth(check, registration, nil, loggers...)
}

func NewRouterWithAuth(check ReadyCheck, registration RegistrationService, login LoginService, loggers ...*slog.Logger) *gin.Engine {
	logger := slog.Default()
	if len(loggers) > 0 && loggers[0] != nil {
		logger = loggers[0]
	}

	router := gin.New()
	router.Use(requestIDMiddleware())
	router.Use(accessLogMiddleware(logger))
	router.Use(gin.CustomRecovery(func(c *gin.Context, recovered any) {
		logger.Error("panic recovered", "request_id", c.GetString("request_id"), "panic_type", fmt.Sprintf("%T", recovered))
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}))
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/readyz", func(c *gin.Context) {
		if check == nil || check() != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})
	router.POST("/api/v1/auth/register", newRegistrationHandler(registration))
	router.POST("/api/v1/auth/login", loginRateLimitMiddleware(newLoginRateLimiter(loginRateLimit, loginRateLimitWindow, loginRateLimitEntries, nil)), newLoginHandler(login))
	return router
}
