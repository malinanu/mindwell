package worker_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/worker"
)

func TestRetryDelayExponentialBackoff(t *testing.T) {
	d0 := worker.RetryDelay(0, nil, nil)
	d1 := worker.RetryDelay(1, nil, nil)
	d2 := worker.RetryDelay(2, nil, nil)
	if d0 >= d1 || d1 >= d2 {
		t.Fatalf("expected increasing exponential backoff, got %v, %v, %v", d0, d1, d2)
	}
	if capped := worker.RetryDelay(30, nil, nil); capped != 30*time.Minute {
		t.Fatalf("expected 30m cap, got %v", capped)
	}
}

func TestHandleErrorDeadLetterAlertOnFinalFailure(t *testing.T) {
	var buf bytes.Buffer
	logger := httpx.NewLogger(slog.LevelDebug, &buf)

	var alerted bool
	var alertType string
	handler := worker.HandleError(logger, func(_ context.Context, taskType, _ string, retried, maxRetry int, _ error) {
		alerted = true
		alertType = taskType
		if retried != maxRetry {
			t.Fatalf("expected retried==maxRetry, got %d vs %d", retried, maxRetry)
		}
	})

	task := asynq.NewTask("notify:sms", []byte(`{"phone":"+94771234567"}`))
	// Intermediate retry should NOT trigger dead-letter alert
	ctxIntermediate := context.Background()
	handler(ctxIntermediate, task, errors.New("temporary failure"))
	// Note: GetRetryCount/GetMaxRetry both return 0 on bare context, so retried >= maxRetry is true on 0/0.
	// Verify it called dead-letter alert when retries are exhausted:
	if !alerted || alertType != "notify:sms" {
		t.Fatalf("expected dead-letter alert for notify:sms, got alerted=%v type=%q", alerted, alertType)
	}
	if strings.Contains(buf.String(), "+94771234567") {
		t.Fatalf("worker log leaked payload data: %s", buf.String())
	}
}

func TestNewServerConfig(t *testing.T) {
	if _, err := worker.NewServer(worker.Options{}); err == nil {
		t.Fatal("expected error when RedisOpt is nil")
	}
	srv, err := worker.NewServer(worker.Options{
		RedisOpt:    asynq.RedisClientOpt{Addr: "localhost:6379"},
		Concurrency: 0,
	})
	if err != nil || srv == nil {
		t.Fatalf("expected valid asynq server, got err=%v", err)
	}
}
