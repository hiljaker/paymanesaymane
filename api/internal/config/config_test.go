package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"ENV", "PORT", "APP_BASE_URL", "AUTO_MIGRATE", "DATABASE_URL", "MIGRATIONS_DATABASE_URL",
		"DB_MAX_CONNS", "SESSION_SECRET", "SESSION_TTL", "ALLOWED_ORIGINS", "TRUSTED_PROXIES",
		"AUTH_RATE_LIMIT_PER_MINUTE", "API_RATE_LIMIT_PER_MINUTE", "BODY_LIMIT_BYTES", "LOG_LEVEL",
		"RESEND_API_KEY", "EMAIL_FROM",
	} {
		t.Setenv(key, "")
	}
}

func TestLoadDevelopmentDefaults(t *testing.T) {
	clearEnv(t)
	t.Setenv("ENV", "development")
	t.Setenv("SESSION_SECRET", strings.Repeat("s", 32))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Port != "8080" || cfg.SessionTTL != 720*time.Hour || cfg.DBMaxConns != 10 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.IsProduction() {
		t.Fatalf("IsProduction() should be false")
	}
	if len(cfg.AllowedOrigins) != 1 || cfg.AllowedOrigins[0] != "http://localhost:3000" {
		t.Fatalf("unexpected default origins: %v", cfg.AllowedOrigins)
	}
	if cfg.AuthRateLimitPerMinute != 10 || cfg.APIRateLimitPerMinute != 600 || cfg.BodyLimitBytes != 1<<20 {
		t.Fatalf("unexpected limits: %+v", cfg)
	}
	if cfg.LogLevel != slog.LevelInfo || !cfg.AutoMigrate {
		t.Fatalf("unexpected logging/migrate defaults: %+v", cfg)
	}
	if cfg.AppBaseURL != "http://localhost:3000" {
		t.Fatalf("unexpected app base url: %q", cfg.AppBaseURL)
	}
}

func TestLoadDevelopmentEmptySecretGeneratesRandom(t *testing.T) {
	clearEnv(t)
	t.Setenv("ENV", "development")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.SessionSecret) < minSecretBytes {
		t.Fatalf("generated session secret too short: %d", len(cfg.SessionSecret))
	}
}

func TestLoadProductionValidation(t *testing.T) {
	setValidProduction := func(t *testing.T) {
		t.Helper()
		t.Setenv("ENV", "production")
		t.Setenv("DATABASE_URL", "postgres://u:p@host:5432/db?sslmode=require")
		t.Setenv("MIGRATIONS_DATABASE_URL", "postgres://u:p@host:5432/db?sslmode=require")
		t.Setenv("SESSION_SECRET", strings.Repeat("x", 40))
		t.Setenv("ALLOWED_ORIGINS", "https://app.example.test, https://admin.example.test")
	}

	t.Run("valid configuration", func(t *testing.T) {
		clearEnv(t)
		setValidProduction(t)
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if !cfg.IsProduction() || cfg.MigrationsDatabaseURL == "" {
			t.Fatalf("unexpected production config: %+v", cfg)
		}
		if len(cfg.AllowedOrigins) != 2 || cfg.AllowedOrigins[1] != "https://admin.example.test" {
			t.Fatalf("unexpected origins: %v", cfg.AllowedOrigins)
		}
	})

	cases := []struct {
		name   string
		mutate func(*testing.T)
	}{
		{name: "missing database url", mutate: func(t *testing.T) { t.Setenv("DATABASE_URL", "") }},
		{name: "missing session secret", mutate: func(t *testing.T) { t.Setenv("SESSION_SECRET", "") }},
		{name: "short session secret", mutate: func(t *testing.T) { t.Setenv("SESSION_SECRET", "terlalu-pendek") }},
		{name: "missing allowed origins", mutate: func(t *testing.T) { t.Setenv("ALLOWED_ORIGINS", "") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			setValidProduction(t)
			tc.mutate(t)
			if _, err := Load(); err == nil {
				t.Fatalf("Load should fail for %s", tc.name)
			}
		})
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
	}{
		{name: "unknown env", env: map[string]string{"ENV": "staging"}},
		{name: "invalid log level", env: map[string]string{"LOG_LEVEL": "verbose"}},
		{name: "invalid session ttl", env: map[string]string{"SESSION_TTL": "bukan-durasi"}},
		{name: "zero session ttl", env: map[string]string{"SESSION_TTL": "0s"}},
		{name: "negative auth rate limit", env: map[string]string{"AUTH_RATE_LIMIT_PER_MINUTE": "-1"}},
		{name: "negative api rate limit", env: map[string]string{"API_RATE_LIMIT_PER_MINUTE": "-1"}},
		{name: "zero body limit", env: map[string]string{"BODY_LIMIT_BYTES": "0"}},
		{name: "zero db max conns", env: map[string]string{"DB_MAX_CONNS": "0"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("ENV", "development")
			t.Setenv("SESSION_SECRET", strings.Repeat("y", 32))
			for key, value := range tc.env {
				t.Setenv(key, value)
			}
			if _, err := Load(); err == nil {
				t.Fatalf("Load should fail for %s", tc.name)
			}
		})
	}
}

func TestLoadLogLevels(t *testing.T) {
	levels := map[string]slog.Level{
		"debug": slog.LevelDebug,
		"info":  slog.LevelInfo,
		"warn":  slog.LevelWarn,
		"error": slog.LevelError,
		"DEBUG": slog.LevelDebug,
	}
	for raw, want := range levels {
		t.Run(raw, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("ENV", "development")
			t.Setenv("SESSION_SECRET", strings.Repeat("z", 32))
			t.Setenv("LOG_LEVEL", raw)
			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.LogLevel != want {
				t.Fatalf("LogLevel = %v, want %v", cfg.LogLevel, want)
			}
		})
	}
}
