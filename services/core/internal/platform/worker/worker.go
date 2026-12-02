package worker

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/hibiken/asynq"
)

const (
	QueueCritical = "critical"
	QueueDefault  = "default"
	QueueLow      = "low"

	TaskAuditVerify = "audit:verify"
)

// DeadLetterAlertFunc is invoked when a task exhausts all retries.
// Implementations must never log or forward protected health data.
type DeadLetterAlertFunc func(ctx context.Context, taskType string, taskID string, retried int, maxRetry int, err error)

// Options configures the asynq worker server.
type Options struct {
	RedisOpt     asynq.RedisConnOpt
	Concurrency  int
	Logger       *slog.Logger
	OnDeadLetter DeadLetterAlertFunc
}

// RetryDelay returns an exponential back-off duration capped at 30 minutes.
func RetryDelay(n int, _ error, _ *asynq.Task) time.Duration {
	secs := math.Pow(2, float64(n+1))
	d := time.Duration(secs) * time.Second
	if d > 30*time.Minute {
		return 30 * time.Minute
	}
	return d
}

// HandleError logs task failures without payload data and triggers dead-letter alerts on final failure.
func HandleError(logger *slog.Logger, onDeadLetter DeadLetterAlertFunc) asynq.ErrorHandlerFunc {
	return func(ctx context.Context, task *asynq.Task, err error) {
		retried, _ := asynq.GetRetryCount(ctx)
		maxRetry, _ := asynq.GetMaxRetry(ctx)
		taskID, _ := asynq.GetTaskID(ctx)

		if logger != nil {
			logger.Error("worker_task_failed",
				slog.String("task_type", task.Type()),
				slog.String("task_id", taskID),
				slog.Int("retried", retried),
				slog.Int("max_retry", maxRetry),
				slog.String("error", err.Error()),
			)
		}

		if retried >= maxRetry && onDeadLetter != nil {
			onDeadLetter(ctx, task.Type(), taskID, retried, maxRetry, err)
		}
	}
}

// NewServer constructs an asynq.Server configured with critical/default/low queues and retry/DLQ policies.
func NewServer(opts Options) (*asynq.Server, error) {
	if opts.RedisOpt == nil {
		return nil, fmt.Errorf("redis opt is required")
	}
	conc := opts.Concurrency
	if conc <= 0 {
		conc = 10
	}
	srv := asynq.NewServer(opts.RedisOpt, asynq.Config{
		Concurrency: conc,
		Queues: map[string]int{
			QueueCritical: 6,
			QueueDefault:  3,
			QueueLow:      1,
		},
		RetryDelayFunc: RetryDelay,
		ErrorHandler:   HandleError(opts.Logger, opts.OnDeadLetter),
	})
	return srv, nil
}
