// Package config loads backend settings from environment variables.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the backend runtime configuration, sourced from the environment.
// Values are documented in .env.example.
type Config struct {
	// Env is the deployment environment: development | test | production.
	Env string
	// Port is the HTTP listen port.
	Port string
	// LogLevel is a slog level: debug | info | warn | error.
	LogLevel string

	// DatabaseURL is the Postgres connection string (Supabase local port 54322).
	DatabaseURL string

	// SupabaseURL is the Supabase project URL reachable from the backend. It is
	// used to derive the JWKS endpoint.
	SupabaseURL string
	// SupabaseJWTIssuer must match the token `iss` claim. Defaults to
	// SupabaseURL + /auth/v1; override when the public URL differs (for example
	// inside Docker, where Supabase is reached via host.docker.internal but the
	// issued tokens name 127.0.0.1).
	SupabaseJWTIssuer string
	// SupabaseJWTAudience is the expected `aud` claim (Supabase: authenticated).
	SupabaseJWTAudience string
	// SupabaseJWTSecret enables the legacy HS256 fallback when set.
	SupabaseJWTSecret string

	// OpenFinanceProvider selects the open-finance adapter: malvo (default) | mock.
	OpenFinanceProvider string
	// MalvoBaseURL is the Malvo API base URL (default https://api.malvo.io).
	MalvoBaseURL string
	// MalvoClientID and MalvoClientSecret authenticate server-side Malvo API calls.
	MalvoClientID     string
	MalvoClientSecret string
	// MalvoWebhookSecret verifies Malvo-Signature HMAC-SHA256 webhook headers.
	MalvoWebhookSecret string

	// ReadHeaderTimeout guards against slow-client attacks.
	ReadHeaderTimeout time.Duration
	// ShutdownTimeout bounds graceful shutdown of in-flight requests.
	ShutdownTimeout time.Duration
}

// Load reads the environment and returns a validated Config.
func Load() (Config, error) {
	supabaseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/")

	cfg := Config{
		Env:                 getenv("APP_ENV", "development"),
		Port:                getenv("PORT", "8080"),
		LogLevel:            strings.ToLower(getenv("LOG_LEVEL", "info")),
		DatabaseURL:         strings.TrimSpace(os.Getenv("DATABASE_URL")),
		SupabaseURL:         supabaseURL,
		SupabaseJWTIssuer:   strings.TrimRight(getenv("SUPABASE_JWT_ISSUER", supabaseURL+"/auth/v1"), "/"),
		SupabaseJWTAudience: getenv("SUPABASE_JWT_AUDIENCE", "authenticated"),
		SupabaseJWTSecret:   strings.TrimSpace(os.Getenv("SUPABASE_JWT_SECRET")),
		OpenFinanceProvider: strings.ToLower(getenv("OPENFINANCE_PROVIDER", "malvo")),
		MalvoBaseURL:        strings.TrimRight(getenv("MALVO_BASE_URL", "https://api.malvo.io"), "/"),
		MalvoClientID:       strings.TrimSpace(os.Getenv("MALVO_CLIENT_ID")),
		MalvoClientSecret:   strings.TrimSpace(os.Getenv("MALVO_CLIENT_SECRET")),
		MalvoWebhookSecret:  strings.TrimSpace(os.Getenv("MALVO_WEBHOOK_SECRET")),
		ReadHeaderTimeout:   10 * time.Second,
		ShutdownTimeout:     10 * time.Second,
	}

	portNum, err := strconv.Atoi(cfg.Port)
	if err != nil || portNum < 1 || portNum > 65535 {
		return Config{}, fmt.Errorf("PORT must be a number between 1 and 65535, got %q", cfg.Port)
	}

	switch cfg.OpenFinanceProvider {
	case "malvo", "mock":
	default:
		return Config{}, fmt.Errorf("OPENFINANCE_PROVIDER must be malvo or mock, got %q", cfg.OpenFinanceProvider)
	}

	switch cfg.Env {
	case "development", "test", "production":
	default:
		return Config{}, fmt.Errorf("APP_ENV must be development, test or production, got %q", cfg.Env)
	}

	if _, err := parseLevel(cfg.LogLevel); err != nil {
		return Config{}, err
	}

	// Part 01 made persistence and auth mandatory: every /api/v1 route needs a
	// provisioned user, and the health endpoints stay unauthenticated.
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.SupabaseURL == "" {
		return Config{}, fmt.Errorf("SUPABASE_URL is required")
	}

	if v := os.Getenv("HTTP_SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("HTTP_SHUTDOWN_TIMEOUT is invalid: %w", err)
		}
		cfg.ShutdownTimeout = d
	}

	return cfg, nil
}

// Level returns the configured slog level. Load() already validated it.
func (c Config) Level() slog.Level {
	level, err := parseLevel(c.LogLevel)
	if err != nil {
		return slog.LevelInfo
	}
	return level
}

// IsProduction reports whether the backend runs in production mode.
func (c Config) IsProduction() bool { return c.Env == "production" }

// Addr is the HTTP listen address.
func (c Config) Addr() string { return ":" + c.Port }

// JWKSURL is the Supabase JSON Web Key Set endpoint.
func (c Config) JWKSURL() string { return c.SupabaseURL + "/auth/v1/.well-known/jwks.json" }

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseLevel(s string) (slog.Level, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(s)); err != nil {
		return 0, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error, got %q", s)
	}
	return level, nil
}
