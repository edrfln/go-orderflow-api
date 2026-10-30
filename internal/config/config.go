// Package config loads application configuration from environment variables.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

// Config holds all runtime settings.
type Config struct {
	Env         string
	Port        string
	LogLevel    slog.Level
	LogFormat   string
	DatabaseURL string
	RedisAddr   string
	JWTSecret   string
	JWTExpiry   time.Duration
}

// Load reads configuration from the environment, applying defaults and validating required values.
func Load() (*Config, error) {
	expiry, err := time.ParseDuration(get("JWT_EXPIRY", "15m"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRY: %w", err)
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(get("LOG_LEVEL", "info"))); err != nil {
		return nil, fmt.Errorf("invalid LOG_LEVEL: %w", err)
	}

	cfg := &Config{
		Env:         get("APP_ENV", "development"),
		Port:        get("PORT", "8080"),
		LogLevel:    level,
		LogFormat:   strings.ToLower(get("LOG_FORMAT", "text")),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisAddr:   get("REDIS_ADDR", "localhost:6379"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		JWTExpiry:   expiry,
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	return cfg, nil
}

// ValidateAPI checks settings only the HTTP API needs (the worker does not use JWT).
func (c *Config) ValidateAPI() error {
	if len(c.JWTSecret) < 16 {
		return fmt.Errorf("JWT_SECRET is required (min 16 chars)")
	}
	return nil
}

// NewLogger builds a slog.Logger according to the config.
func (c *Config) NewLogger() *slog.Logger {
	opts := &slog.HandlerOptions{Level: c.LogLevel}
	var h slog.Handler = slog.NewTextHandler(os.Stdout, opts)
	if c.LogFormat == "json" {
		h = slog.NewJSONHandler(os.Stdout, opts)
	}
	return slog.New(h)
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
