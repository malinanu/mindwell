package config_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/mindwell-lk/mindwell/services/core/internal/platform/config"
)

func validEnv() map[string]string {
	return map[string]string{ // #nosec G101 -- test fixture only
		"APP_ENV":         "development",
		"LOG_LEVEL":       "debug",
		"DATABASE_URL":    "postgres://mindwell:mindwell_dev@localhost:5432/mindwell?sslmode=disable",
		"REDIS_URL":       "redis://localhost:6379/0",
		"KEK_PROVIDER":    "file",
		"KEK_FILE_PATH":   ".dev-kek.key",
		"BLIND_INDEX_KEY": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		"SESSION_SECRET":  "dev-session-secret-change-in-production-32bytes",
	}
}

func mapLookup(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

func TestLoadValid(t *testing.T) {
	cfg, err := config.LoadFromLookup(mapLookup(validEnv()))
	if err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
	if cfg.AppEnv != "development" {
		t.Fatalf("expected development, got %s", cfg.AppEnv)
	}
	if cfg.SMTPPort != 1025 {
		t.Fatalf("expected default SMTPPort 1025, got %d", cfg.SMTPPort)
	}
}

func TestLoadMissingRequired(t *testing.T) {
	required := []string{"DATABASE_URL", "REDIS_URL", "KEK_FILE_PATH", "BLIND_INDEX_KEY", "SESSION_SECRET"}
	for _, key := range required {
		env := validEnv()
		delete(env, key)
		_, err := config.LoadFromLookup(mapLookup(env))
		if err == nil {
			t.Fatalf("expected error when %s is missing", key)
		}
		if !strings.Contains(err.Error(), key) {
			t.Fatalf("expected error message to mention %s, got: %v", key, err)
		}
	}
}

func TestLoadInvalidValues(t *testing.T) {
	cases := []struct {
		name  string
		key   string
		value string
		want  string
	}{
		{"invalid APP_ENV", "APP_ENV", "qa", "APP_ENV"},
		{"invalid LOG_LEVEL", "LOG_LEVEL", "verbose", "LOG_LEVEL"},
		{"invalid DATABASE_URL", "DATABASE_URL", "mysql://localhost/db", "DATABASE_URL"},
		{"invalid REDIS_URL", "REDIS_URL", "http://localhost:6379", "REDIS_URL"},
		{"invalid KEK_PROVIDER", "KEK_PROVIDER", "aws", "KEK_PROVIDER"},
		{"short BLIND_INDEX_KEY", "BLIND_INDEX_KEY", "short", "BLIND_INDEX_KEY"},
		{"short SESSION_SECRET", "SESSION_SECRET", "short", "SESSION_SECRET"},
		{"invalid SMTP_PORT", "SMTP_PORT", "abc", "SMTP_PORT"},
		{"invalid WORKER_CONCURRENCY", "WORKER_CONCURRENCY", "0", "WORKER_CONCURRENCY"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := validEnv()
			env[tc.key] = tc.value
			_, err := config.LoadFromLookup(mapLookup(env))
			if err == nil {
				t.Fatalf("expected error for %s=%q", tc.key, tc.value)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error to mention %s, got %v", tc.want, err)
			}
		})
	}
}

func TestLoadOCIVaultRequiresKeyID(t *testing.T) {
	env := validEnv()
	env["KEK_PROVIDER"] = "oci"
	delete(env, "KEK_FILE_PATH")
	_, err := config.LoadFromLookup(mapLookup(env))
	if err == nil || !strings.Contains(err.Error(), "OCI_VAULT_KEY_ID") {
		t.Fatalf("expected OCI_VAULT_KEY_ID error, got: %v", err)
	}
}

func TestConfigLogValueRedactsSecrets(t *testing.T) {
	cfg, err := config.LoadFromLookup(mapLookup(validEnv()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	logger.Info("startup", "config", cfg)

	out := buf.String()
	if strings.Contains(out, cfg.SessionSecret) || strings.Contains(out, cfg.BlindIndexKey) || strings.Contains(out, cfg.DatabaseURL) {
		t.Fatalf("config log output leaked secret: %s", out)
	}
}
