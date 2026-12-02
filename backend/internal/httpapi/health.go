package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Pinger interface {
	Ping(ctx interface{ Done() <-chan struct{} }) error
}

// ReadyCheck is kept small so readiness behavior can be tested without a real database.
type ReadyCheck func() error

func NewRouter(check ReadyCheck) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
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
	return router
}
