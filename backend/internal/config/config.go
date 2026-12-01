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

	// DatabaseURL is the Postgres connection string. Optional until the store
	// lands (Part 02); parsed and validated as far as possible here.
	DatabaseURL string
	// SupabaseURL is the Supabase project URL used for JWT (JWKS) verification.
	// Optional until auth lands (Part 01).
	SupabaseURL string

	// ReadHeaderTimeout guards against slow-client attacks.
	ReadHeaderTimeout time.Duration
	// ShutdownTimeout bounds graceful shutdown of in-flight requests.
	ShutdownTimeout time.Duration
}

// Load reads the environment and returns a validated Config.
func Load() (Config, error) {
	cfg := Config{
		Env:               getenv("APP_ENV", "development"),
		Port:              getenv("PORT", "8080"),
		LogLevel:          strings.ToLower(getenv("LOG_LEVEL", "info")),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		SupabaseURL:       strings.TrimRight(os.Getenv("SUPABASE_URL"), "/"),
		ReadHeaderTimeout: 10 * time.Second,
		ShutdownTimeout:   10 * time.Second,
	}

	if _, err := strconv.Atoi(cfg.Port); err != nil {
		return Config{}, fmt.Errorf("PORT must be a number, got %q", cfg.Port)
	}

	switch cfg.Env {
	case "development", "test", "production":
	default:
		return Config{}, fmt.Errorf("APP_ENV must be development, test or production, got %q", cfg.Env)
	}

	if _, err := parseLevel(cfg.LogLevel); err != nil {
		return Config{}, err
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
