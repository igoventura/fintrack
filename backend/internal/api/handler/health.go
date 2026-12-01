// Package handler contains the HTTP handlers. Part 00 ships health only;
// domain handlers (accounts, transactions, ...) arrive in later parts.
package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// HealthResponse is the body returned by GET /health.
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Time    string `json:"time"`
	Uptime  string `json:"uptime"`
}

// Health reports liveness. Served at /health and aliased at /api/health so the
// browser can reach it through the Vite proxy.
func Health(startedAt time.Time) gin.HandlerFunc {
	return func(c *gin.Context) {
		now := time.Now().UTC()
		c.JSON(http.StatusOK, HealthResponse{
			Status:  "ok",
			Service: "fintrack-api",
			Time:    now.Format(time.RFC3339),
			Uptime:  now.Sub(startedAt).Round(time.Second).String(),
		})
	}
}
