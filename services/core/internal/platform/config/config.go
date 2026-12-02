package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime configuration for the MindWell API and worker.
type Config struct {
	AppEnv             string
	LogLevel           slog.Level
	APIAddr            string
	CORSAllowedOrigins []string

	DatabaseURL string
	RedisURL    string

	KEKProvider   string
	KEKFilePath   string
	OCIVaultKeyID string
	BlindIndexKey string

	SessionSecret string

	LiveKitURL       string
	LiveKitAPIKey    string
	LiveKitAPISecret string

	StorageEndpoint  string
	StorageBucket    string
	StorageAccessKey string
	StorageSecretKey string
	StorageUseSSL    bool

	SMTPHost string
	SMTPPort int
	SMTPFrom string

	SMSProvider string
	ClamAVAddr  string

	WorkerConcurrency int
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
}

// LogValue implements slog.LogValuer so secrets are never logged.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("app_env", c.AppEnv),
		slog.String("api_addr", c.APIAddr),
		slog.String("kek_provider", c.KEKProvider),
		slog.String("storage_bucket", c.StorageBucket),
		slog.String("sms_provider", c.SMSProvider),
		slog.Int("worker_concurrency", c.WorkerConcurrency),
	)
}

// Load reads configuration from environment variables and validates all required fields.
func Load() (Config, error) {
	return LoadFromLookup(os.LookupEnv)
}

// LoadFromLookup reads and validates configuration using a custom lookup function (for testing).
func LoadFromLookup(lookup func(string) (string, bool)) (Config, error) {
	var errs []string
	get := func(key, fallback string) string {
		if v, ok := lookup(key); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
		return fallback
	}
	require := func(key string) string {
		v, ok := lookup(key)
		if !ok || strings.TrimSpace(v) == "" {
			errs = append(errs, fmt.Sprintf("missing required env var %s", key))
			return ""
		}
		return strings.TrimSpace(v)
	}

	appEnv := get("APP_ENV", "development")
	switch appEnv {
	case "development", "staging", "production":
	default:
		errs = append(errs, fmt.Sprintf("invalid APP_ENV %q: must be development, staging, or production", appEnv))
	}

	logLevelStr := strings.ToLower(get("LOG_LEVEL", "info"))
	var logLevel slog.Level
	switch logLevelStr {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn", "warning":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		errs = append(errs, fmt.Sprintf("invalid LOG_LEVEL %q: must be debug, info, warn, or error", logLevelStr))
	}

	dbURL := require("DATABASE_URL")
	if dbURL != "" && !strings.HasPrefix(dbURL, "postgres://") && !strings.HasPrefix(dbURL, "postgresql://") {
		errs = append(errs, "invalid DATABASE_URL: must start with postgres:// or postgresql://")
	}

	redisURL := require("REDIS_URL")
	if redisURL != "" && !strings.HasPrefix(redisURL, "redis://") && !strings.HasPrefix(redisURL, "rediss://") {
		errs = append(errs, "invalid REDIS_URL: must start with redis:// or rediss://")
	}

	kekProvider := get("KEK_PROVIDER", "file")
	var kekFilePath, ociKeyID string
	switch kekProvider {
	case "file":
		kekFilePath = require("KEK_FILE_PATH")
	case "oci":
		ociKeyID = require("OCI_VAULT_KEY_ID")
	default:
		errs = append(errs, fmt.Sprintf("invalid KEK_PROVIDER %q: must be file or oci", kekProvider))
	}

	blindIndexKey := require("BLIND_INDEX_KEY")
	if blindIndexKey != "" && len(blindIndexKey) < 32 {
		errs = append(errs, "invalid BLIND_INDEX_KEY: must be at least 32 characters")
	}

	sessionSecret := require("SESSION_SECRET")
	if sessionSecret != "" && len(sessionSecret) < 32 {
		errs = append(errs, "invalid SESSION_SECRET: must be at least 32 characters")
	}

	smtpPortStr := get("SMTP_PORT", "1025")
	smtpPort, err := strconv.Atoi(smtpPortStr)
	if err != nil || smtpPort <= 0 || smtpPort > 65535 {
		errs = append(errs, fmt.Sprintf("invalid SMTP_PORT %q: must be a valid port 1-65535", smtpPortStr))
	}

	useSSLStr := get("STORAGE_USE_SSL", "false")
	useSSL, err := strconv.ParseBool(useSSLStr)
	if err != nil {
		errs = append(errs, fmt.Sprintf("invalid STORAGE_USE_SSL %q: must be true or false", useSSLStr))
	}

	workerConcStr := get("WORKER_CONCURRENCY", "10")
	workerConc, err := strconv.Atoi(workerConcStr)
	if err != nil || workerConc <= 0 {
		errs = append(errs, fmt.Sprintf("invalid WORKER_CONCURRENCY %q: must be a positive integer", workerConcStr))
	}

	if len(errs) > 0 {
		return Config{}, errors.New("configuration error: " + strings.Join(errs, "; "))
	}

	var corsOrigins []string
	for _, origin := range strings.Split(get("CORS_ALLOWED_ORIGINS", "http://localhost:3000"), ",") {
		if trimmed := strings.TrimSpace(origin); trimmed != "" {
			corsOrigins = append(corsOrigins, trimmed)
		}
	}

	return Config{
		AppEnv:             appEnv,
		LogLevel:           logLevel,
		APIAddr:            get("API_ADDR", ":8080"),
		CORSAllowedOrigins: corsOrigins,
		DatabaseURL:        dbURL,
		RedisURL:           redisURL,
		KEKProvider:        kekProvider,
		KEKFilePath:        kekFilePath,
		OCIVaultKeyID:      ociKeyID,
		BlindIndexKey:      blindIndexKey,
		SessionSecret:      sessionSecret,
		LiveKitURL:         get("LIVEKIT_URL", "http://localhost:7880"),
		LiveKitAPIKey:      get("LIVEKIT_API_KEY", ""),
		LiveKitAPISecret:   get("LIVEKIT_API_SECRET", ""),
		StorageEndpoint:    get("STORAGE_ENDPOINT", "http://localhost:9000"),
		StorageBucket:      get("STORAGE_BUCKET", "mindwell-dev"),
		StorageAccessKey:   get("STORAGE_ACCESS_KEY", ""),
		StorageSecretKey:   get("STORAGE_SECRET_KEY", ""),
		StorageUseSSL:      useSSL,
		SMTPHost:           get("SMTP_HOST", "localhost"),
		SMTPPort:           smtpPort,
		SMTPFrom:           get("SMTP_FROM", "noreply@mindwell.local"),
		SMSProvider:        get("SMS_PROVIDER", "fake"),
		ClamAVAddr:         get("CLAMAV_ADDR", "localhost:3310"),
		WorkerConcurrency:  workerConc,
		ReadTimeout:        15 * time.Second,
		WriteTimeout:       30 * time.Second,
	}, nil
}
