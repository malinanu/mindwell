package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/admin"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/billing"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/content"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/entitlements"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/identity"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/intake"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/matching"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/messaging"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/notes"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/notifications"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/orgs"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/practitioners"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/privacy"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/safety"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/scheduling"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/supervision"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/video"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/wellness"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/clamav"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/config"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db/sqlcgen"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/mailer"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/push"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/sms"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/storage"
	"github.com/redis/go-redis/v9"
)

const apiVersion = "0.2.0"

// ReadinessChecker verifies dependencies for /v1/ready.
type ReadinessChecker interface {
	CheckPostgres(ctx context.Context) error
	CheckRedis(ctx context.Context) error
}

type liveChecker struct {
	pgPing    func(ctx context.Context) error
	redisPing func(ctx context.Context) error
}

func (c liveChecker) CheckPostgres(ctx context.Context) error { return c.pgPing(ctx) }
func (c liveChecker) CheckRedis(ctx context.Context) error    { return c.redisPing(ctx) }

type (
	identityHandler      = identity.Handler
	consentHandler       = consent.Handler
	notificationsHandler = notifications.Handler
	adminHandler         = admin.Handler
	safetyHandler        = safety.Handler
	practitionersHandler = practitioners.Handler
	entitlementsHandler  = entitlements.Handler
	schedulingHandler    = scheduling.Handler
	intakeHandler        = intake.Handler
	messagingHandler     = messaging.Handler
	matchingHandler      = matching.Handler
	videoHandler         = video.Handler
	notesHandler         = notes.Handler
	billingHandler       = billing.Handler
	contentHandler       = content.Handler
	privacyHandler       = privacy.Handler
	wellnessHandler      = wellness.Handler
	orgsHandler          = orgs.Handler
)

// Server implements httpx.ServerInterface generated from api/openapi.yaml.
type Server struct {
	checker ReadinessChecker
	*identityHandler
	*consentHandler
	*notificationsHandler
	*adminHandler
	*safetyHandler
	*practitionersHandler
	*entitlementsHandler
	*schedulingHandler
	*intakeHandler
	*messagingHandler
	*matchingHandler
	*videoHandler
	*notesHandler
	*billingHandler
	*contentHandler
	*privacyHandler
	*wellnessHandler
	*orgsHandler
}

// NewServer constructs a Server for tests (health/ready only) or full API wiring.
func NewServer(checker ReadinessChecker, handlers ...any) *Server {
	s := &Server{checker: checker}
	for _, h := range handlers {
		switch v := h.(type) {
		case *identity.Handler:
			s.identityHandler = v
		case *consent.Handler:
			s.consentHandler = v
		case *notifications.Handler:
			s.notificationsHandler = v
		case *admin.Handler:
			s.adminHandler = v
		case *safety.Handler:
			s.safetyHandler = v
		case *practitioners.Handler:
			s.practitionersHandler = v
		case *entitlements.Handler:
			s.entitlementsHandler = v
		case *scheduling.Handler:
			s.schedulingHandler = v
		case *intake.Handler:
			s.intakeHandler = v
		case *messaging.Handler:
			s.messagingHandler = v
		case *matching.Handler:
			s.matchingHandler = v
		case *video.Handler:
			s.videoHandler = v
		case *notes.Handler:
			s.notesHandler = v
		case *billing.Handler:
			s.billingHandler = v
		case *content.Handler:
			s.contentHandler = v
		case *privacy.Handler:
			s.privacyHandler = v
		case *wellness.Handler:
			s.wellnessHandler = v
		case *orgs.Handler:
			s.orgsHandler = v
		}
	}
	return s
}

func (s *Server) GetHealth(c *gin.Context) {
	c.JSON(http.StatusOK, httpx.HealthResponse{
		Status:  "ok",
		Version: apiVersion,
	})
}

func (s *Server) GetReady(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	pgStatus := "ok"
	redisStatus := "ok"
	ready := true

	if s.checker == nil {
		ready = false
		pgStatus = "unavailable"
		redisStatus = "unavailable"
	} else {
		if err := s.checker.CheckPostgres(ctx); err != nil {
			ready = false
			pgStatus = "unavailable"
		}
		if err := s.checker.CheckRedis(ctx); err != nil {
			ready = false
			redisStatus = "unavailable"
		}
	}

	if !ready {
		httpx.WriteError(c, http.StatusServiceUnavailable, "not_ready", "Service dependencies unavailable", nil)
		return
	}

	c.JSON(http.StatusOK, httpx.ReadyResponse{
		Status:   "ready",
		Postgres: pgStatus,
		Redis:    redisStatus,
	})
}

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
		logger.Error("api_db_connect_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	redisOpts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		logger.Error("api_redis_parse_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	rdb := redis.NewClient(redisOpts)
	defer func() { _ = rdb.Close() }()

	kekProvider, err := buildKEKProvider(cfg)
	if err != nil {
		logger.Error("api_kms_init_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	cipher, err := crypto.NewEnvelopeCipher(kekProvider, crypto.NewMemoryDEKStore(), 10*time.Minute)
	if err != nil {
		logger.Error("api_crypto_init_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	queries := sqlcgen.New(pool)
	auditStore := audit.NewPGStore(queries)
	auditWriter := audit.NewWriter(auditStore)

	var smsSender sms.Sender = &sms.FakeSender{}
	if cfg.SMSProvider == "textlk" {
		smsSender = sms.NewTextLKAdapter(sms.TextLKConfig{APIKey: os.Getenv("TEXTLK_API_KEY"), SenderID: os.Getenv("TEXTLK_SENDER_ID")})
	}
	mailSender := mailer.NewSMTPAdapter(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPFrom)
	pushSender := &push.FakeSender{}

	redisOpt, err := asynq.ParseRedisURI(cfg.RedisURL)
	if err != nil {
		logger.Error("api_asynq_parse_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	asynqClient := asynq.NewClient(redisOpt)
	defer func() { _ = asynqClient.Close() }()

	idStore := identity.NewPGStore(queries)
	idCache := identity.NewRedisCache(rdb)
	bidxKey := []byte(cfg.BlindIndexKey)
	idSvc := identity.NewService(idStore, idCache, cipher, bidxKey, auditWriter, smsSender, mailSender, identity.NewHIBPBreachChecker(), os.Getenv("APP_PUBLIC_URL"))
	consentStore := consent.NewPGStore(queries)
	consentSvc := consent.NewService(consentStore, auditWriter)
	notifSvc := notifications.NewService(notifications.NewPGStore(queries), smsSender, mailSender, pushSender, asynqClient)
	adminSvc := admin.NewService(admin.NewPGStore(queries), idStore, idCache, consentSvc, bidxKey, auditWriter)
	safetySvc := safety.NewService(safety.NewPGStore(queries), auditWriter, notifSvc, asynqClient, nil, nil)
	safetySvc.SetConfigReader(adminSvc)
	var scanner clamav.Scanner = &clamav.FakeScanner{RejectEICAR: true}
	if cfg.ClamAVAddr != "" {
		scanner = clamav.NewClamdScanner(cfg.ClamAVAddr)
	}
	pracSvc := practitioners.NewService(practitioners.NewPGStore(queries), idStore, consentStore, cipher, scanner, storage.NewMemoryObjectStore(cipher), auditWriter)
	creditsSvc := entitlements.NewService()
	schedSvc := scheduling.NewService(creditsSvc, notifSvc, nil)
	msgSvc := messaging.NewService(cipher, safetySvc, auditWriter)
	matchSvc := matching.NewService(pracSvc, msgSvc, auditWriter)
	intakeSvc := intake.NewService(cipher, consentSvc, safetySvc, auditWriter, matchSvc.IsActivelyAssigned)
	supSvc := supervision.NewService(cipher)
	videoSvc := video.NewService(schedSvc, cfg.LiveKitURL, cfg.LiveKitAPIKey, cfg.LiveKitAPISecret)
	notesSvc := notes.NewService(cipher, schedSvc, auditWriter, supSvc.IsSupervisor)
	billingSvc := billing.NewService(creditsSvc, auditWriter, os.Getenv("PAYHERE_MERCHANT_ID"), os.Getenv("PAYHERE_MERCHANT_SECRET"), os.Getenv("PAYHERE_URL"))
	contentSvc := content.NewService(content.NewPGStore(queries), auditWriter)
	privacySvc := privacy.NewService(auditWriter)
	wellnessSvc := wellness.NewService(cipher, safetySvc)
	orgsSvc := orgs.NewService(creditsSvc, bidxKey, orgs.NewPGStore(queries, pool))

	r := httpx.NewRouter(httpx.RouterOptions{
		Logger:             logger,
		RateLimitStore:     httpx.NewRedisRateLimitStore(rdb),
		RateLimitMax:       120,
		RateLimitWin:       time.Minute,
		ReleaseMode:        cfg.AppEnv == "production",
		CORSAllowedOrigins: cfg.CORSAllowedOrigins,
	})

	srv := NewServer(
		liveChecker{
			pgPing:    pool.Ping,
			redisPing: func(c context.Context) error { return rdb.Ping(c).Err() },
		},
		identity.NewHandler(idSvc, cfg.AppEnv != "development"),
		consent.NewHandler(consentSvc),
		notifications.NewHandler(notifSvc),
		admin.NewHandler(adminSvc),
		safety.NewHandler(safetySvc),
		practitioners.NewHandler(pracSvc),
		entitlements.NewHandler(creditsSvc),
		scheduling.NewHandler(schedSvc),
		intake.NewHandler(intakeSvc),
		messaging.NewHandler(msgSvc),
		matching.NewHandler(matchSvc, intakeMatchingAdapter{svc: intakeSvc}),
		video.NewHandler(videoSvc),
		notes.NewHandler(notesSvc),
		billing.NewHandler(billingSvc),
		content.NewHandler(contentSvc),
		privacy.NewHandler(privacySvc),
		wellness.NewHandler(wellnessSvc),
		orgs.NewHandler(orgsSvc),
	)

	httpx.RegisterHandlersWithOptions(r, srv, httpx.GinServerOptions{
		BaseURL:     "/v1",
		Middlewares: []httpx.MiddlewareFunc{httpx.RouteAuthMiddleware(idSvc)},
	})

	httpSrv := &http.Server{
		Addr:              cfg.APIAddr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
	}

	go func() {
		logger.Info("api_listening", slog.Any("config", cfg))
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("api_listen_failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}

type intakeMatchingAdapter struct {
	svc *intake.Service
}

func (a intakeMatchingAdapter) LatestPreferences(ctx context.Context, actor authz.Actor, ipHash string) (matching.ClientPreferences, error) {
	res, err := a.svc.GetLatest(ctx, actor, actor.UserID, ipHash)
	if err != nil {
		return matching.ClientPreferences{}, err
	}
	riskLevel := res.RiskLevel
	if scored := intake.ScoreRisk(res.Answers); scored > riskLevel {
		riskLevel = scored
	}
	return matching.PreferencesFromAnswers(res.Answers, riskLevel), nil
}

func buildKEKProvider(cfg config.Config) (kms.KEKProvider, error) {
	if cfg.KEKProvider == "oci_vault" {
		return kms.NewOCIVaultKEKProvider(cfg.OCIVaultKeyID)
	}
	return kms.NewFileKEKProvider(cfg.KEKFilePath)
}
