package config_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/igoventura/fintrack/backend/internal/config"
)

func setBaseEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "")
	t.Setenv("PORT", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("DATABASE_URL", "postgresql://postgres:postgres@127.0.0.1:54322/postgres")
	t.Setenv("SUPABASE_URL", "http://127.0.0.1:54321/")
	t.Setenv("SUPABASE_JWT_ISSUER", "")
	t.Setenv("SUPABASE_JWT_AUDIENCE", "")
	t.Setenv("SUPABASE_JWT_SECRET", "")
	t.Setenv("OPENFINANCE_PROVIDER", "")
	t.Setenv("MALVO_BASE_URL", "")
	t.Setenv("MALVO_CLIENT_ID", "")
	t.Setenv("MALVO_CLIENT_SECRET", "")
	t.Setenv("MALVO_WEBHOOK_SECRET", "")
	t.Setenv("HTTP_SHUTDOWN_TIMEOUT", "")
}

func TestLoadDefaults(t *testing.T) {
	setBaseEnv(t)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.Env != "development" || cfg.IsProduction() {
		t.Fatalf("unexpected env: %q", cfg.Env)
	}
	if cfg.Port != "8080" || cfg.Addr() != ":8080" {
		t.Fatalf("unexpected port: %q", cfg.Port)
	}
	if cfg.Level() != slog.LevelInfo {
		t.Fatalf("unexpected log level: %v", cfg.Level())
	}
	if cfg.SupabaseURL != "http://127.0.0.1:54321" {
		t.Fatalf("trailing slash not trimmed: %q", cfg.SupabaseURL)
	}
	if cfg.SupabaseJWTIssuer != "http://127.0.0.1:54321/auth/v1" {
		t.Fatalf("unexpected issuer: %q", cfg.SupabaseJWTIssuer)
	}
	if cfg.JWKSURL() != "http://127.0.0.1:54321/auth/v1/.well-known/jwks.json" {
		t.Fatalf("unexpected JWKS URL: %q", cfg.JWKSURL())
	}
	if cfg.OpenFinanceProvider != "malvo" {
		t.Fatalf("unexpected provider: %q", cfg.OpenFinanceProvider)
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Fatalf("unexpected shutdown timeout: %v", cfg.ShutdownTimeout)
	}
}

func TestLoadValidationErrors(t *testing.T) {
	cases := []struct {
		name  string
		key   string
		value string
	}{
		{"missing database url", "DATABASE_URL", ""},
		{"missing supabase url", "SUPABASE_URL", ""},
		{"invalid port text", "PORT", "abc"},
		{"port out of range zero", "PORT", "0"},
		{"port out of range high", "PORT", "70000"},
		{"invalid env", "APP_ENV", "staging"},
		{"invalid log level", "LOG_LEVEL", "verbose"},
		{"invalid openfinance provider", "OPENFINANCE_PROVIDER", "pluggy"},
		{"invalid shutdown timeout", "HTTP_SHUTDOWN_TIMEOUT", "notaduration"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setBaseEnv(t)
			t.Setenv(tc.key, tc.value)
			if _, err := config.Load(); err == nil {
				t.Fatalf("expected error for %s=%q, got nil", tc.key, tc.value)
			}
		})
	}
}

func TestLoadProductionAndOverrides(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("PORT", "9090")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("OPENFINANCE_PROVIDER", "mock")
	t.Setenv("HTTP_SHUTDOWN_TIMEOUT", "25s")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if !cfg.IsProduction() {
		t.Fatal("expected IsProduction() to be true")
	}
	if cfg.Port != "9090" || cfg.Level() != slog.LevelDebug || cfg.OpenFinanceProvider != "mock" {
		t.Fatalf("unexpected overrides: %+v", cfg)
	}
	if cfg.ShutdownTimeout != 25*time.Second {
		t.Fatalf("unexpected shutdown timeout: %v", cfg.ShutdownTimeout)
	}
}
