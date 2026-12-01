// Command server runs the Fintrack HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api"
	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/auth"
	"github.com/igoventura/fintrack/backend/internal/config"
	"github.com/igoventura/fintrack/backend/internal/logging"
	"github.com/igoventura/fintrack/backend/internal/openfinance"
	"github.com/igoventura/fintrack/backend/internal/openfinance/malvo"
	openfinancemock "github.com/igoventura/fintrack/backend/internal/openfinance/mock"
	"github.com/igoventura/fintrack/backend/internal/reconcile"
	"github.com/igoventura/fintrack/backend/internal/store"
	"github.com/igoventura/fintrack/backend/migrations"
)

func main() {
	if err := run(); err != nil {
		// The logger may not exist yet (config errors), so keep this plain.
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("fatal", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := logging.New(cfg.Level(), slog.String("env", cfg.Env))
	startedAt := time.Now().UTC()

	// Startup work (DB connect, migrations, JWKS config) happens before the
	// listener so a misconfigured deploy fails fast.
	startCtx, cancelStart := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancelStart()

	db, err := store.Open(startCtx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.Migrate(startCtx, migrations.FS); err != nil {
		return err
	}
	logger.Info("database ready")

	verifier, err := auth.NewVerifier(auth.VerifierConfig{
		Issuer:      cfg.SupabaseJWTIssuer,
		Audience:    cfg.SupabaseJWTAudience,
		JWKSURL:     cfg.JWKSURL(),
		HS256Secret: cfg.SupabaseJWTSecret,
	})
	if err != nil {
		return err
	}

	var provider openfinance.Provider
	switch cfg.OpenFinanceProvider {
	case "mock":
		provider = openfinancemock.New()
	default:
		provider = malvo.New(malvo.Config{
			BaseURL:       cfg.MalvoBaseURL,
			ClientID:      cfg.MalvoClientID,
			ClientSecret:  cfg.MalvoClientSecret,
			WebhookSecret: cfg.MalvoWebhookSecret,
		})
	}
	reconciler := reconcile.NewEngine(db, reconcile.Config{})
	syncer := openfinance.NewSyncService(provider, db).WithReconciler(reconciler)

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	router := api.NewRouter(api.RouterConfig{
		Logger:         logger,
		StartedAt:      startedAt,
		AuthMiddleware: middleware.Auth(verifier, db),
		Accounts:       db,
		Transactions:   db,
		Categories:     db,
		Transfers:      db,
		Households:     db,
		Connections:    db,
		Investments:    db,
		Syncer:         syncer,
		Reconcile:      db,
	})

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           router,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	// Signal context: SIGINT/SIGTERM triggers graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("http server starting",
			slog.String("addr", cfg.Addr()),
			slog.String("log_level", cfg.LogLevel),
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			return
		}
		serveErr <- nil
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		logger.Info("shutdown signal received", slog.String("signal", "SIGINT/SIGTERM"))
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", slog.String("error", err.Error()))
		return srv.Close()
	}

	logger.Info("http server stopped", slog.Duration("uptime", time.Since(startedAt)))
	return nil
}
