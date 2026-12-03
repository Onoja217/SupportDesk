package httpapi

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ReadyCheck is kept small so readiness behavior can be tested without a real database.
type ReadyCheck func() error

func NewRouter(check ReadyCheck, loggers ...*slog.Logger) *gin.Engine {
	return NewRouterWithRegistration(check, nil, loggers...)
}

// NewRouterWithRegistration wires registration explicitly so the HTTP layer stays
// independent of persistence construction and can be tested with a service stub.
func NewRouterWithRegistration(check ReadyCheck, registration RegistrationService, loggers ...*slog.Logger) *gin.Engine {
	logger := slog.Default()
	if len(loggers) > 0 && loggers[0] != nil {
		logger = loggers[0]
	}

	router := gin.New()
	router.Use(requestIDMiddleware())
	router.Use(accessLogMiddleware(logger))
	router.Use(gin.CustomRecovery(func(c *gin.Context, recovered any) {
		// Panic values can contain request data or other secrets; log only the value's type.
		logger.Error("panic recovered",
			"request_id", c.GetString("request_id"),
			"panic_type", fmt.Sprintf("%T", recovered),
		)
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
	return router
}
