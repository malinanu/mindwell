package httpx_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

func TestLoggerRedactsPHIFields(t *testing.T) {
	var buf bytes.Buffer
	logger := httpx.NewLogger(slog.LevelDebug, &buf)

	logger.Info("sensitive_event",
		slog.String("user_id", "u-123"),
		slog.String("body", "secret message text"),
		slog.String("answers", "yes to self harm"),
		slog.String("notes", "clinical observation"),
		slog.String("phone", "+94771234567"),
		slog.String("email", "client@example.lk"),
		slog.Group("nested",
			slog.String("EMAIL", "upper@example.lk"),
			slog.String("safe_field", "visible"),
		),
	)

	out := buf.String()
	forbidden := []string{
		"secret message text",
		"yes to self harm",
		"clinical observation",
		"+94771234567",
		"client@example.lk",
		"upper@example.lk",
	}
	for _, s := range forbidden {
		if strings.Contains(out, s) {
			t.Fatalf("log output leaked protected value %q: %s", s, out)
		}
	}
	if !strings.Contains(out, "u-123") || !strings.Contains(out, "visible") {
		t.Fatalf("expected non-PHI fields to remain visible in log: %s", out)
	}
	if strings.Count(out, "[REDACTED]") != 6 {
		t.Fatalf("expected 6 redacted markers, got %d in: %s", strings.Count(out, "[REDACTED]"), out)
	}
}

type phiLogValuer struct {
	UserID      string
	Email       string
	RiskDetails string
}

func (p phiLogValuer) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("user_id", p.UserID),
		slog.String("email", p.Email),
		slog.String("risk_details", p.RiskDetails),
	)
}

func TestLoggerLogValuerAndWithAttrsRedaction(t *testing.T) {
	var buf bytes.Buffer
	logger := httpx.NewLogger(slog.LevelDebug, &buf).
		With("phone", "+94770001111").
		WithGroup("ctx")

	logger.Info("valuer_event",
		slog.Any("payload", phiLogValuer{
			UserID:      "u-999",
			Email:       "hidden@example.lk",
			RiskDetails: "suicidal ideation",
		}),
		slog.String("score", "21"),
	)

	out := buf.String()
	for _, leak := range []string{"+94770001111", "hidden@example.lk", "suicidal ideation", "21"} {
		if strings.Contains(out, leak) {
			t.Fatalf("log leaked protected value %q: %s", leak, out)
		}
	}
	if !strings.Contains(out, "u-999") {
		t.Fatalf("expected user_id to remain visible: %s", out)
	}
}
type memRateStore struct {
	mu     sync.Mutex
	counts map[string]int
}

func (m *memRateStore) Allow(_ context.Context, key string, limit int, window time.Duration) (bool, time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.counts == nil {
		m.counts = make(map[string]int)
	}
	m.counts[key]++
	if m.counts[key] > limit {
		return false, window, nil
	}
	return true, 0, nil
}

func TestRouterMiddlewareAndRateLimit(t *testing.T) {
	var logBuf bytes.Buffer
	logger := httpx.NewLogger(slog.LevelInfo, &logBuf)
	store := &memRateStore{}

	r := httpx.NewRouter(httpx.RouterOptions{
		Logger:         logger,
		RateLimitStore: store,
		RateLimitMax:   2,
		RateLimitWin:   time.Minute,
	})
	r.GET("/v1/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	r.GET("/v1/panic", func(_ *gin.Context) {
		panic("boom")
	})

	// 1st request: 200 + security headers + request ID
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/ping", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if w.Header().Get(httpx.RequestIDHeader) == "" {
		t.Fatal("expected X-Request-ID header")
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("expected X-Content-Type-Options: nosniff")
	}
	if w.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("expected X-Frame-Options: DENY")
	}

	// 2nd request: 200
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/ping", nil))
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 on 2nd request, got %d", w2.Code)
	}

	// 3rd request: 429 rate limited
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/ping", nil))
	if w3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on 3rd request, got %d", w3.Code)
	}
	var env httpx.ErrorEnvelope
	if err := json.Unmarshal(w3.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal 429 body: %v", err)
	}
	if env.Error.Code != "rate_limited" {
		t.Fatalf("expected rate_limited code, got %s", env.Error.Code)
	}

	// Panic recovery returns 500 ErrorEnvelope
	wPanic := httptest.NewRecorder()
	r.ServeHTTP(wPanic, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/panic", nil))
	if wPanic.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on panic, got %d", wPanic.Code)
	}
	var panicEnv httpx.ErrorEnvelope
	if err := json.Unmarshal(wPanic.Body.Bytes(), &panicEnv); err != nil {
		t.Fatalf("unmarshal panic body: %v", err)
	}
	if panicEnv.Error.Code != "internal_error" {
		t.Fatalf("expected internal_error code, got %s", panicEnv.Error.Code)
	}
}

func TestRouterCORSPreflight(t *testing.T) {
	r := httpx.NewRouter(httpx.RouterOptions{
		CORSAllowedOrigins: []string{"http://localhost:3000"},
	})
	req := httptest.NewRequestWithContext(context.Background(), http.MethodOptions, "/v1/auth/signup", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for preflight OPTIONS, got %d", w.Code)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("expected Access-Control-Allow-Origin http://localhost:3000, got %q", got)
	}
	if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("expected Access-Control-Allow-Credentials true, got %q", got)
	}
}
