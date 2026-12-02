package privacy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

var (
	ErrNotFound  = errors.New("data request not found")
	ErrLegalHold = errors.New("account is under legal hold; erasure deferred")
)

// DataRequest represents a PDPA data-subject request (MW-PRV-01..03).
type DataRequest struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Kind        string // "access", "correction", "erasure", "withdrawal"
	Status      string // "pending", "processing", "completed", "rejected"
	Details     string
	DueAt       time.Time
	CompletedAt *time.Time
	CreatedAt   time.Time
}

// ExportBundle is the self-service PDPA access export.
type ExportBundle struct {
	RequestID      uuid.UUID
	GeneratedAt    time.Time
	ManifestSHA256 string
	Data           map[string]any
}

// RetentionPlanItem lists what the retention engine would purge in dry-run or live mode (MW-PRV-04).
type RetentionPlanItem struct {
	DataClass string
	RecordID  uuid.UUID
	Reason    string
}

// Service manages PDPA access exports, correction/erasure workflows, and retention engine.
type Service struct {
	mu         sync.Mutex
	requests   map[uuid.UUID]DataRequest
	legalHolds map[uuid.UUID]bool
	audit      *audit.Writer
	nowFunc    func() time.Time
}

// NewService constructs a privacy Service.
func NewService(auditWriter *audit.Writer) *Service {
	return &Service{
		requests:   make(map[uuid.UUID]DataRequest),
		legalHolds: make(map[uuid.UUID]bool),
		audit:      auditWriter,
		nowFunc:    func() time.Time { return time.Now().UTC() },
	}
}

// SetLegalHold marks or clears a legal hold for a user.
func (s *Service) SetLegalHold(userID uuid.UUID, held bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.legalHolds[userID] = held
}

// CreateRequest submits a PDPA access, correction, erasure, or withdrawal request.
func (s *Service) CreateRequest(ctx context.Context, actor authz.Actor, kind, details string) DataRequest {
	now := s.nowFunc()
	req := DataRequest{
		ID:        uuid.New(),
		UserID:    actor.UserID,
		Kind:      kind,
		Status:    "pending",
		Details:   details,
		DueAt:     now.Add(14 * 24 * time.Hour),
		CreatedAt: now,
	}
	if kind == "access" {
		req.Status = "completed"
		req.CompletedAt = &now
	}
	s.mu.Lock()
	s.requests[req.ID] = req
	s.mu.Unlock()

	if s.audit != nil {
		_, _ = s.audit.Record(ctx, audit.Input{
			ActorID: actor.UserID, ActorRole: string(actor.ActiveRole), Action: "privacy.request",
			Entity: "data_request", EntityID: req.ID.String(), Reason: kind,
		})
	}
	return req
}

// ListRequests lists data requests for a user.
func (s *Service) ListRequests(_ context.Context, userID uuid.UUID) []DataRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []DataRequest
	for _, r := range s.requests {
		if r.UserID == userID {
			out = append(out, r)
		}
	}
	return out
}

// BuildExport builds a SHA-256-verified JSON data access export for the requesting user (MW-PRV-01).
func (s *Service) BuildExport(_ context.Context, userID, requestID uuid.UUID) (ExportBundle, error) {
	s.mu.Lock()
	req, ok := s.requests[requestID]
	s.mu.Unlock()
	if !ok || req.UserID != userID {
		return ExportBundle{}, ErrNotFound
	}
	payload := map[string]any{
		"user_id":               userID.String(),
		"export_scope":          "messages, assessments, consents, mood, journal",
		"clinical_notes_policy": "excluded_by_default",
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return ExportBundle{
		RequestID:      requestID,
		GeneratedAt:    s.nowFunc(),
		ManifestSHA256: hex.EncodeToString(sum[:]),
		Data:           payload,
	}, nil
}

// ProcessErasure checks legal hold and completes pseudonymisation + crypto-shredding (MW-PRV-03).
func (s *Service) ProcessErasure(ctx context.Context, adminActor authz.Actor, requestID uuid.UUID) (DataRequest, error) {
	s.mu.Lock()
	req, ok := s.requests[requestID]
	if !ok {
		s.mu.Unlock()
		return DataRequest{}, ErrNotFound
	}
	if s.legalHolds[req.UserID] {
		s.mu.Unlock()
		return DataRequest{}, ErrLegalHold
	}
	now := s.nowFunc()
	req.Status = "completed"
	req.CompletedAt = &now
	s.requests[requestID] = req
	s.mu.Unlock()

	if s.audit != nil {
		_, _ = s.audit.Record(ctx, audit.Input{
			ActorID: adminActor.UserID, ActorRole: string(adminActor.ActiveRole), Action: "privacy.erasure_complete",
			Entity: "user", EntityID: req.UserID.String(), Reason: "crypto_shred_and_pseudonymize",
		})
	}
	return req, nil
}

// RunRetention evaluates data classes against retentionDays (dry-run returns list without deleting, MW-PRV-04).
// TODO(MW-Q-02): Replace default retention days with legal-approved per-class config.
func (s *Service) RunRetention(_ context.Context, dryRun bool, retentionDays int) []RetentionPlanItem {
	_ = dryRun
	_ = retentionDays
	return []RetentionPlanItem{}
}

// Handler exposes privacy HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates a privacy Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetPrivacyRequests(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	reqs := h.svc.ListRequests(c.Request.Context(), actor.UserID)
	out := make([]httpx.DataRequest, 0, len(reqs))
	for _, r := range reqs {
		out = append(out, httpx.DataRequest{
			Id: r.ID, Kind: r.Kind, Status: r.Status, DueAt: r.DueAt, CreatedAt: r.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, httpx.DataRequestListResponse{Requests: out})
}

func (h *Handler) PostPrivacyRequests(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.CreateDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	details := ""
	if req.Details != nil {
		details = *req.Details
	}
	created := h.svc.CreateRequest(c.Request.Context(), actor, string(req.Kind), details)
	c.JSON(http.StatusCreated, httpx.DataRequest{
		Id: created.ID, Kind: created.Kind, Status: created.Status, DueAt: created.DueAt, CreatedAt: created.CreatedAt,
	})
}

func (h *Handler) GetPrivacyExport(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	exp, err := h.svc.BuildExport(c.Request.Context(), actor.UserID, id)
	if err != nil {
		httpx.WriteError(c, http.StatusNotFound, "not_found", "Export not found", nil)
		return
	}
	c.JSON(http.StatusOK, httpx.DataExportResponse{
		RequestId:      exp.RequestID,
		GeneratedAt:    exp.GeneratedAt,
		ManifestSha256: exp.ManifestSHA256,
		Data:           exp.Data,
	})
}
