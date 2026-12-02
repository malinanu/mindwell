package safety

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

// Handler exposes safety HTTP handlers.
type Handler struct {
	svc *Service
}

// NewHandler creates a safety Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetHelpResources(c *gin.Context, params httpx.GetHelpResourcesParams) {
	locale := "en"
	if params.Locale != nil {
		locale = string(*params.Locale)
	}
	res := h.svc.GetHelpResourcesWithContext(c.Request.Context(), locale)
	lines := make([]httpx.HelpLine, 0, len(res.Lines))
	for _, l := range res.Lines {
		lines = append(lines, httpx.HelpLine{
			Number:      l.Number,
			Label:       l.Label,
			Description: l.Description,
		})
	}
	c.JSON(http.StatusOK, httpx.HelpResourcesResponse{
		Locale:             res.Locale,
		NotEmergencyNotice: res.NotEmergencyNotice,
		Lines:              lines,
	})
}

func (h *Handler) GetRiskFlags(c *gin.Context, params httpx.GetRiskFlagsParams) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	status := ""
	if params.Status != nil {
		status = string(*params.Status)
	}
	flags, err := h.svc.ListFlags(c.Request.Context(), actor, status, hashIP(c.ClientIP()))
	if err != nil {
		h.writeSafetyError(c, err)
		return
	}
	out := make([]httpx.RiskFlag, 0, len(flags))
	for _, f := range flags {
		out = append(out, mapRiskFlag(f))
	}
	c.JSON(http.StatusOK, httpx.RiskFlagListResponse{Flags: out})
}

func (h *Handler) PostRiskFlags(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.CreateRiskFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	note := ""
	if req.Note != nil {
		note = *req.Note
	}
	flag, err := h.svc.RaiseFlag(c.Request.Context(), actor, req.ClientId, string(req.Source), int32(req.Level), note, hashIP(c.ClientIP())) //nolint:gosec // level validated 0..3
	if err != nil {
		h.writeSafetyError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapRiskFlag(flag))
}

func (h *Handler) PostRiskFlagAck(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	flag, err := h.svc.AcknowledgeFlag(c.Request.Context(), actor, id, hashIP(c.ClientIP()))
	if err != nil {
		h.writeSafetyError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapRiskFlag(flag))
}

func (h *Handler) PostRiskFlagAction(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.RiskFlagActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	flag, err := h.svc.LogAction(c.Request.Context(), actor, id, req.Action, req.Summary, hashIP(c.ClientIP()))
	if err != nil {
		h.writeSafetyError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapRiskFlag(flag))
}

func (h *Handler) PostRiskFlagClose(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.CloseRiskFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	flag, err := h.svc.CloseFlag(c.Request.Context(), actor, id, req.Outcome, hashIP(c.ClientIP()))
	if err != nil {
		h.writeSafetyError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapRiskFlag(flag))
}

func (h *Handler) writeSafetyError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "forbidden", "Access denied", nil)
	case errors.Is(err, ErrOutcomeMissing), errors.Is(err, ErrConflict):
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "not_found", "Risk flag not found", nil)
	default:
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "An unexpected error occurred", nil)
	}
}

func mapRiskFlag(f RiskFlag) httpx.RiskFlag {
	var assigned *uuid.UUID
	if f.AssignedTo != uuid.Nil {
		a := f.AssignedTo
		assigned = &a
	}
	var outcome *string
	if f.Outcome != "" {
		o := f.Outcome
		outcome = &o
	}
	return httpx.RiskFlag{
		Id:              f.ID,
		ClientId:        f.ClientID,
		Source:          httpx.RiskFlagSource(f.Source),
		Level:           int(f.Level),
		Status:          httpx.RiskFlagStatus(f.Status),
		AssignedTo:      assigned,
		EscalationLevel: int(f.EscalationLevel),
		Outcome:         outcome,
		CreatedAt:       f.CreatedAt,
		AcknowledgedAt:  f.AcknowledgedAt,
		ClosedAt:        f.ClosedAt,
	}
}

func hashIP(ip string) string {
	if ip == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(ip))
	return hex.EncodeToString(sum[:])
}
