package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	envProduction  = "production"
	envTest        = "test"
	envDevelopment = "development"

	defaultDatabaseURL = "postgres://paymanesaymane:paymanesaymane@localhost:5432/paymanesaymane?sslmode=disable" // #nosec G101 -- kredensial dummy PostgreSQL lokal, bukan production
	defaultEmailFrom   = "PayManeSayMane <onboarding@resend.dev>"
	minSecretBytes     = 32
)

type Config struct {
	Env                    string
	Port                   string
	DatabaseURL            string
	MigrationsDatabaseURL  string
	DBMaxConns             int32
	SessionSecret          []byte
	SessionTTL             time.Duration
	AllowedOrigins         []string
	TrustedProxies         []string
	AuthRateLimitPerMinute int
	APIRateLimitPerMinute  int
	BodyLimitBytes         int64
	ImportMaxBytes         int64
	LogLevel               slog.Level
	AppBaseURL             string
	ResendAPIKey           string
	EmailFrom              string
	VAPIDPublicKey         string
	VAPIDPrivateKey        string
	VAPIDSubject           string
	RunWorker              bool
	AutoMigrate            bool
}

func (c Config) IsProduction() bool {
	return c.Env == envProduction
}

func Load() (Config, error) {
	env := envOrDefault("ENV", envProduction)
	if env != envProduction && env != envTest && env != envDevelopment {
		return Config{}, fmt.Errorf("ENV harus production, test, atau development: %q", env)
	}

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		if env == envProduction {
			return Config{}, errors.New("DATABASE_URL wajib diisi di production")
		}
		databaseURL = defaultDatabaseURL
	}
	migrationsURL := strings.TrimSpace(os.Getenv("MIGRATIONS_DATABASE_URL"))
	if migrationsURL == "" {
		migrationsURL = databaseURL
	}

	sessionSecret, err := loadSessionSecret(env)
	if err != nil {
		return Config{}, err
	}

	sessionTTL, err := durationEnv("SESSION_TTL", 720*time.Hour)
	if err != nil {
		return Config{}, err
	}
	if sessionTTL <= 0 {
		return Config{}, errors.New("SESSION_TTL harus lebih dari 0")
	}

	vapidPublicKey := strings.TrimSpace(os.Getenv("VAPID_PUBLIC_KEY"))
	vapidPrivateKey := strings.TrimSpace(os.Getenv("VAPID_PRIVATE_KEY"))
	vapidSubject := strings.TrimSpace(os.Getenv("VAPID_SUBJECT"))
	if vapidSubject == "" {
		vapidSubject = "mailto:admin@example.com"
	}
	runWorker := strings.EqualFold(strings.TrimSpace(os.Getenv("RUN_WORKER")), "true")

	allowedOrigins := splitList(os.Getenv("ALLOWED_ORIGINS"))
	if len(allowedOrigins) == 0 {
		if env == envProduction {
			return Config{}, errors.New("ALLOWED_ORIGINS wajib diisi di production")
		}
		allowedOrigins = []string{"http://localhost:3000"}
	}

	dbMaxConns, err := intEnv("DB_MAX_CONNS", 10)
	if err != nil {
		return Config{}, err
	}
	if dbMaxConns <= 0 {
		return Config{}, errors.New("DB_MAX_CONNS harus lebih dari 0")
	}

	authRateLimit, err := intEnv("AUTH_RATE_LIMIT_PER_MINUTE", 10)
	if err != nil {
		return Config{}, err
	}
	if authRateLimit < 0 {
		return Config{}, errors.New("AUTH_RATE_LIMIT_PER_MINUTE tidak boleh negatif")
	}

	apiRateLimit, err := intEnv("API_RATE_LIMIT_PER_MINUTE", 600)
	if err != nil {
		return Config{}, err
	}
	if apiRateLimit < 0 {
		return Config{}, errors.New("API_RATE_LIMIT_PER_MINUTE tidak boleh negatif")
	}

	bodyLimit, err := int64Env("BODY_LIMIT_BYTES", 1<<20)
	if err != nil {
		return Config{}, err
	}
	if bodyLimit <= 0 {
		return Config{}, errors.New("BODY_LIMIT_BYTES harus lebih dari 0")
	}

	importMaxBytes, err := int64Env("IMPORT_MAX_BYTES", 5<<20)
	if err != nil {
		return Config{}, err
	}
	if importMaxBytes <= 0 {
		return Config{}, errors.New("IMPORT_MAX_BYTES harus lebih dari 0")
	}

	logLevel, err := parseLogLevel(envOrDefault("LOG_LEVEL", "info"))
	if err != nil {
		return Config{}, err
	}

	emailFrom := strings.TrimSpace(os.Getenv("EMAIL_FROM"))
	if emailFrom == "" {
		emailFrom = defaultEmailFrom
	}

	return Config{
		Env:                    env,
		Port:                   envOrDefault("PORT", "8080"),
		DatabaseURL:            databaseURL,
		MigrationsDatabaseURL:  migrationsURL,
		DBMaxConns:             int32(dbMaxConns),
		SessionSecret:          sessionSecret,
		SessionTTL:             sessionTTL,
		AllowedOrigins:         allowedOrigins,
		TrustedProxies:         splitList(os.Getenv("TRUSTED_PROXIES")),
		AuthRateLimitPerMinute: authRateLimit,
		APIRateLimitPerMinute:  apiRateLimit,
		BodyLimitBytes:         bodyLimit,
		ImportMaxBytes:         importMaxBytes,
		LogLevel:               logLevel,
		AppBaseURL:             strings.TrimRight(envOrDefault("APP_BASE_URL", "http://localhost:3000"), "/"),
		ResendAPIKey:           strings.TrimSpace(os.Getenv("RESEND_API_KEY")),
		EmailFrom:              emailFrom,
		VAPIDPublicKey:         vapidPublicKey,
		VAPIDPrivateKey:        vapidPrivateKey,
		VAPIDSubject:           vapidSubject,
		RunWorker:              runWorker,
		AutoMigrate:            boolEnv("AUTO_MIGRATE", true),
	}, nil
}

func loadSessionSecret(env string) ([]byte, error) {
	raw := strings.TrimSpace(os.Getenv("SESSION_SECRET"))
	if raw != "" {
		if len(raw) < minSecretBytes {
			return nil, fmt.Errorf("SESSION_SECRET minimal %d byte", minSecretBytes)
		}
		return []byte(raw), nil
	}
	if env == envProduction {
		return nil, errors.New("SESSION_SECRET wajib diisi di production (minimal 32 byte)")
	}
	secret := make([]byte, minSecretBytes)
	if _, err := rand.Read(secret); err != nil {
		return nil, fmt.Errorf("generate dev session secret: %w", err)
	}
	fmt.Fprintln(os.Stderr, "WARN: SESSION_SECRET kosong; memakai secret acak sementara untuk lingkungan non-production")
	return []byte(hex.EncodeToString(secret)), nil
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func splitList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func intEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s tidak valid: %w", key, err)
	}
	return value, nil
}

func int64Env(key string, fallback int64) (int64, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s tidak valid: %w", key, err)
	}
	return value, nil
}

func boolEnv(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return value
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s tidak valid: %w", key, err)
	}
	return value, nil
}

func parseLogLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("LOG_LEVEL tidak dikenal: %q", raw)
	}
}
