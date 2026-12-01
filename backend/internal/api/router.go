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

// RouterConfig holds the dependencies the router needs. AuthMiddleware is
// required; it guards every /api/v1 route.
type RouterConfig struct {
	Logger         *slog.Logger
	StartedAt      time.Time
	AuthMiddleware gin.HandlerFunc
}

// NewRouter builds the Gin engine with global middleware and routes.
// StartedAt is used by the health endpoint to report uptime.
func NewRouter(cfg RouterConfig) *gin.Engine {
	if cfg.AuthMiddleware == nil {
		panic("api: AuthMiddleware is required")
	}

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(middleware.AccessLog(cfg.Logger))
	r.Use(middleware.Recovery(cfg.Logger))

	r.NoRoute(response.NotFound)
	r.NoMethod(response.MethodNotAllowed)

	health := handler.Health(cfg.StartedAt)
	r.GET("/health", health)
	// /api prefix is what the Vite dev proxy forwards; keep the alias so the
	// same endpoint is reachable from the browser and from Docker healthchecks.
	r.GET("/api/health", health)

	v1 := r.Group("/api/v1")
	v1.Use(cfg.AuthMiddleware)
	v1.GET("/me", handler.Me())

	return r
}
