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
	Accounts       handler.AccountStore
	Transactions   handler.TransactionStore
	Categories     handler.CategoryStore
	Transfers      handler.TransferStore
}

// NewRouter builds the Gin engine with global middleware and routes.
// StartedAt is used by the health endpoint to report uptime.
func NewRouter(cfg RouterConfig) *gin.Engine {
	if cfg.AuthMiddleware == nil {
		panic("api: AuthMiddleware is required")
	}
	if cfg.Accounts == nil {
		panic("api: Accounts store is required")
	}
	if cfg.Transactions == nil {
		panic("api: Transactions store is required")
	}
	if cfg.Categories == nil {
		panic("api: Categories store is required")
	}
	if cfg.Transfers == nil {
		panic("api: Transfers store is required")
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

	accounts := v1.Group("/accounts")
	accounts.GET("", handler.ListAccounts(cfg.Accounts))
	accounts.POST("", handler.CreateAccount(cfg.Accounts))
	accounts.GET("/:id", handler.GetAccount(cfg.Accounts))
	accounts.PATCH("/:id", handler.UpdateAccount(cfg.Accounts))
	accounts.DELETE("/:id", handler.DeleteAccount(cfg.Accounts))

	transactions := v1.Group("/transactions")
	transactions.GET("", handler.ListTransactions(cfg.Transactions))
	transactions.POST("", handler.CreateTransaction(cfg.Transactions, cfg.Accounts, cfg.Categories))
	transactions.GET("/:id", handler.GetTransaction(cfg.Transactions))
	transactions.PATCH("/:id", handler.UpdateTransaction(cfg.Transactions, cfg.Accounts, cfg.Categories))
	transactions.DELETE("/:id", handler.DeleteTransaction(cfg.Transactions))

	transfers := v1.Group("/transfers")
	transfers.POST("", handler.CreateTransfer(cfg.Transfers, cfg.Accounts))
	transfers.DELETE("/:id", handler.DeleteTransfer(cfg.Transfers))

	categories := v1.Group("/categories")
	categories.GET("", handler.ListCategories(cfg.Categories))
	categories.POST("", handler.CreateCategory(cfg.Categories))
	categories.PATCH("/:id", handler.UpdateCategory(cfg.Categories))
	categories.DELETE("/:id", handler.DeleteCategory(cfg.Categories))

	return r
}
