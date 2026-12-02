package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

type stubChecker struct {
	pgErr    error
	redisErr error
}

func (s stubChecker) CheckPostgres(_ context.Context) error { return s.pgErr }
func (s stubChecker) CheckRedis(_ context.Context) error    { return s.redisErr }

func TestHealthAndReadyEndpoints(t *testing.T) {
	r := httpx.NewRouter(httpx.RouterOptions{})
	v1 := r.Group("/v1")
	httpx.RegisterHandlers(v1, NewServer(stubChecker{}))

	// /v1/health
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/health", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /v1/health, got %d", w.Code)
	}
	var hr httpx.HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &hr); err != nil {
		t.Fatalf("unmarshal health: %v", err)
	}
	if hr.Status != "ok" {
		t.Fatalf("expected status ok, got %s", hr.Status)
	}

	// /v1/ready when healthy
	wReady := httptest.NewRecorder()
	r.ServeHTTP(wReady, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/ready", nil))
	if wReady.Code != http.StatusOK {
		t.Fatalf("expected 200 on /v1/ready, got %d", wReady.Code)
	}

	// /v1/ready when DB is down
	rDown := httpx.NewRouter(httpx.RouterOptions{})
	httpx.RegisterHandlers(rDown.Group("/v1"), NewServer(stubChecker{pgErr: errors.New("db down")}))
	wDown := httptest.NewRecorder()
	rDown.ServeHTTP(wDown, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/ready", nil))
	if wDown.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on /v1/ready when db down, got %d", wDown.Code)
	}
}
