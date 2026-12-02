package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/notifications"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/safety"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/config"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db/sqlcgen"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/mailer"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/push"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/sms"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	logger := httpx.NewLogger(cfg.LogLevel, os.Stdout)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("worker_db_connect_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	redisOpt, err := asynq.ParseRedisURI(cfg.RedisURL)
	if err != nil {
		logger.Error("worker_redis_parse_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	srv, err := worker.NewServer(worker.Options{
		RedisOpt:    redisOpt,
		Concurrency: cfg.WorkerConcurrency,
		Logger:      logger,
		OnDeadLetter: func(_ context.Context, taskType, taskID string, retried, maxRetry int, err error) {
			logger.Error("dead_letter_alert",
				slog.String("task_type", taskType),
				slog.String("task_id", taskID),
				slog.Int("retried", retried),
				slog.Int("max_retry", maxRetry),
				slog.String("error", err.Error()),
			)
		},
	})
	if err != nil {
		logger.Error("worker_init_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	queries := sqlcgen.New(pool)
	auditStore := audit.NewPGStore(queries)
	verifier := audit.NewVerifier(auditStore)

	var smsSender sms.Sender = &sms.FakeSender{}
	if cfg.SMSProvider == "textlk" {
		smsSender = sms.NewTextLKAdapter(sms.TextLKConfig{APIKey: os.Getenv("TEXTLK_API_KEY"), SenderID: os.Getenv("TEXTLK_SENDER_ID")})
	}
	mailSender := mailer.NewSMTPAdapter(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPFrom)
	notifSvc := notifications.NewService(notifications.NewPGStore(queries), smsSender, mailSender, &push.FakeSender{}, nil)
	safetySvc := safety.NewService(safety.NewPGStore(queries), audit.NewWriter(auditStore), notifSvc, nil, nil, nil)

	mux := asynq.NewServeMux()
	mux.HandleFunc(notifications.TaskSendNotification, notifSvc.HandleTask)
	mux.HandleFunc(safety.TaskCrisisEscalate, safetySvc.HandleEscalationTask)
	mux.HandleFunc(worker.TaskAuditVerify, func(ctx context.Context, _ *asynq.Task) error {
		checked, err := verifier.VerifyChain(ctx)
		if err != nil {
			return err
		}
		logger.Info("audit_chain_verified", slog.Int("entries_checked", checked))
		return nil
	})

	scheduler := asynq.NewScheduler(redisOpt, nil)
	if _, err := scheduler.Register("0 2 * * *", asynq.NewTask(worker.TaskAuditVerify, nil), asynq.Queue(worker.QueueLow)); err != nil {
		logger.Error("scheduler_register_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	go func() {
		if err := scheduler.Run(); err != nil {
			logger.Error("scheduler_stopped", slog.String("error", err.Error()))
		}
	}()

	logger.Info("worker_starting", slog.Any("config", cfg))
	if err := srv.Run(mux); err != nil {
		logger.Error("worker_stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
	<-ctx.Done()
	scheduler.Shutdown()
}
