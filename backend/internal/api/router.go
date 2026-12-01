// Package api wires the HTTP router: middleware, routes and their handlers.
package api

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/handler"
	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/api/response"
)

// NewRouter builds the Gin engine with global middleware and routes.
// startedAt is used by the health endpoint to report uptime.
func NewRouter(logger *slog.Logger, startedAt time.Time) *gin.Engine {
	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(middleware.AccessLog(logger))
	r.Use(middleware.Recovery(logger))

	r.NoRoute(response.NotFound)
	r.NoMethod(response.MethodNotAllowed)

	health := handler.Health(startedAt)
	r.GET("/health", health)
	// /api prefix is what the Vite dev proxy forwards; keep the alias so the
	// same endpoint is reachable from the browser and from Docker healthchecks.
	r.GET("/api/health", health)

	// Authenticated domain routes land under /api/v1 in Part 01+.

	return r
}
