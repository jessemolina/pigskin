package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewHealthzHandler returns a Gin handler for GET /v1/healthz. Emits
// {"status":"ok","version":"v1"}. Intended as a mount-check and a
// stable target for uptime probes; does not touch dependencies.
func NewHealthzHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"version": "v1",
		})
	}
}
