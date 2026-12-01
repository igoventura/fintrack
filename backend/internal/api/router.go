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
	Households     handler.HouseholdStore
	Connections    handler.ConnectionStore
	Investments    handler.InvestmentStore
	Syncer         handler.ConnectionSyncer
	Reconcile      handler.ReconcileStore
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
	if cfg.Households == nil {
		panic("api: Households store is required")
	}
	if cfg.Connections == nil {
		panic("api: Connections store is required")
	}
	if cfg.Investments == nil {
		panic("api: Investments store is required")
	}
	if cfg.Syncer == nil {
		panic("api: Syncer is required")
	}
	if cfg.Reconcile == nil {
		panic("api: Reconcile store is required")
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

	// Provider webhooks are authenticated by provider HMAC signature, not user JWT.
	r.POST("/api/v1/webhooks/malvo", handler.HandleWebhook(cfg.Connections, cfg.Syncer))

	v1 := r.Group("/api/v1")
	v1.Use(cfg.AuthMiddleware)
	v1.GET("/me", handler.Me())

	connections := v1.Group("/connections")
	connections.GET("/provider", handler.GetConnectionProvider(cfg.Syncer))
	connections.POST("/connect-token", handler.CreateConnectToken(cfg.Syncer))
	connections.GET("", handler.ListConnections(cfg.Connections))
	connections.POST("", handler.CreateConnection(cfg.Connections, cfg.Households, cfg.Syncer))
	connections.POST("/:id/sync", handler.SyncConnection(cfg.Connections, cfg.Syncer))
	connections.DELETE("/:id", handler.DisconnectConnection(cfg.Connections, cfg.Syncer))

	v1.GET("/investments", handler.ListInvestments(cfg.Investments, cfg.Households))

	accounts := v1.Group("/accounts")
	accounts.GET("", handler.ListAccounts(cfg.Accounts, cfg.Households))
	accounts.POST("", handler.CreateAccount(cfg.Accounts, cfg.Households))
	accounts.GET("/:id", handler.GetAccount(cfg.Accounts, cfg.Households))
	accounts.PATCH("/:id", handler.UpdateAccount(cfg.Accounts, cfg.Households))
	accounts.DELETE("/:id", handler.DeleteAccount(cfg.Accounts, cfg.Households))

	transactions := v1.Group("/transactions")
	transactions.GET("", handler.ListTransactions(cfg.Transactions, cfg.Households))
	transactions.GET("/tags", handler.ListTransactionTags(cfg.Transactions, cfg.Households))
	transactions.POST("", handler.CreateTransaction(cfg.Transactions, cfg.Accounts, cfg.Categories, cfg.Households))
	transactions.GET("/:id", handler.GetTransaction(cfg.Transactions, cfg.Households))
	transactions.PATCH("/:id", handler.UpdateTransaction(cfg.Transactions, cfg.Accounts, cfg.Categories, cfg.Households))
	transactions.DELETE("/:id", handler.DeleteTransaction(cfg.Transactions, cfg.Transfers, cfg.Households))

	transfers := v1.Group("/transfers")
	transfers.POST("", handler.CreateTransfer(cfg.Transfers, cfg.Accounts, cfg.Households))
	transfers.DELETE("/:id", handler.DeleteTransfer(cfg.Transfers, cfg.Households))

	categories := v1.Group("/categories")
	categories.GET("", handler.ListCategories(cfg.Categories, cfg.Households))
	categories.POST("", handler.CreateCategory(cfg.Categories, cfg.Households))
	categories.PATCH("/:id", handler.UpdateCategory(cfg.Categories, cfg.Households))
	categories.DELETE("/:id", handler.DeleteCategory(cfg.Categories, cfg.Households))

	households := v1.Group("/households")
	households.GET("", handler.ListHouseholds(cfg.Households))
	households.POST("", handler.CreateHousehold(cfg.Households))
	households.GET("/:id", handler.GetHousehold(cfg.Households))
	households.PATCH("/:id", handler.UpdateHousehold(cfg.Households))
	households.DELETE("/:id", handler.DeleteHousehold(cfg.Households))
	households.GET("/:id/members", handler.ListHouseholdMembers(cfg.Households))
	households.POST("/:id/members", handler.AddHouseholdMember(cfg.Households))
	households.PATCH("/:id/members/:userId", handler.UpdateHouseholdMemberRole(cfg.Households))
	households.DELETE("/:id/members/:userId", handler.RemoveHouseholdMember(cfg.Households))

	reconcileGroup := v1.Group("/reconcile")
	reconcileGroup.GET("/unmatched", handler.ListUnmatched(cfg.Reconcile, cfg.Households))
	reconcileGroup.GET("/suggestions", handler.ListSuggestions(cfg.Reconcile, cfg.Households))
	reconcileGroup.GET("/matches", handler.ListReconcileMatches(cfg.Reconcile, cfg.Households))
	reconcileGroup.POST("/match", handler.MatchReconciliation(cfg.Reconcile, cfg.Households))
	reconcileGroup.POST("/ignore", handler.IgnoreReconciliation(cfg.Reconcile, cfg.Households))
	reconcileGroup.POST("/unignore", handler.UnignoreReconciliation(cfg.Reconcile, cfg.Households))

	return r
}
