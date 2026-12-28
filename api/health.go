package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// healthCheck answers the liveness and readiness probes. It does not call the
// Git providers, so that their outages do not take the gateway out of service.
func healthCheck(ctx *gin.Context) {
	RespondJSON(ctx, http.StatusOK, gin.H{"status": "ok"})
}
