package admin

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/identity"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

// Handler exposes admin HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates an admin Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetAdminUsers(c *gin.Context, params httpx.GetAdminUsersParams) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	q := ""
	if params.Query != nil {
		q = *params.Query
	}
	users, roleLists, mfaFlags, err := h.svc.SearchUsers(c.Request.Context(), actor, q, hashIP(c.ClientIP()))
	if err != nil {
		h.writeAdminError(c, err)
		return
	}
	out := make([]httpx.AdminUserSummary, 0, len(users))
	for i, u := range users {
		roles := make([]string, 0, len(roleLists[i]))
		for _, r := range roleLists[i] {
			roles = append(roles, string(r))
		}
		out = append(out, httpx.AdminUserSummary{
			Id:         u.ID,
			Status:     u.Status,
			Locale:     u.Locale,
			Roles:      roles,
			MfaEnabled: mfaFlags[i],
			CreatedAt:  u.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, httpx.AdminUserListResponse{Users: out})
}

func (h *Handler) PostAdminUserSuspend(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.AdminSuspendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	if err := h.svc.SuspendUser(c.Request.Context(), actor, id, req.Suspended, req.Reason, hashIP(c.ClientIP())); err != nil {
		h.writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.StatusResponse{Status: "ok"})
}

func (h *Handler) PostAdminUserResetMfa(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	if err := h.svc.ResetUserMFA(c.Request.Context(), actor, id, hashIP(c.ClientIP())); err != nil {
		h.writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.StatusResponse{Status: "ok"})
}

func (h *Handler) GetAdminUserSessions(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	sessions, err := h.svc.ListUserSessions(c.Request.Context(), actor, id, hashIP(c.ClientIP()))
	if err != nil {
		h.writeAdminError(c, err)
		return
	}
	out := make([]httpx.SessionInfo, 0, len(sessions))
	for _, s := range sessions {
		out = append(out, httpx.SessionInfo{
			Id:         s.ID,
			ActiveRole: string(s.ActiveRole),
			Device:     s.Device,
			CreatedAt:  s.CreatedAt,
			ExpiresAt:  s.ExpiresAt,
			Current:    false,
		})
	}
	c.JSON(http.StatusOK, httpx.SessionListResponse{Sessions: out})
}

func (h *Handler) PostAdminConsentDocument(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.PublishConsentDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	doc, err := h.svc.PublishConsentDocument(c.Request.Context(), actor, string(req.Kind), string(req.Locale), req.Title, req.BodyMd)
	if err != nil {
		h.writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusCreated, consent.MapDocument(doc))
}

func (h *Handler) GetAdminConfig(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	cfgs, err := h.svc.ListConfigs(c.Request.Context(), actor)
	if err != nil {
		h.writeAdminError(c, err)
		return
	}
	out := make([]httpx.PlatformConfig, 0, len(cfgs))
	for _, cfg := range cfgs {
		out = append(out, httpx.PlatformConfig{
			Key:       cfg.Key,
			Version:   int(cfg.Version),
			Value:     cfg.Value,
			UpdatedAt: cfg.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, httpx.PlatformConfigListResponse{Configs: out})
}

func (h *Handler) PutAdminConfigKey(c *gin.Context, key string) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.UpdatePlatformConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	entry, err := h.svc.UpdateConfig(c.Request.Context(), actor, key, req.Value, req.Reason, hashIP(c.ClientIP()))
	if err != nil {
		h.writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.PlatformConfig{
		Key:       entry.Key,
		Version:   int(entry.Version),
		Value:     entry.Value,
		UpdatedAt: entry.UpdatedAt,
	})
}

func (h *Handler) GetAdminAuditLog(c *gin.Context, params httpx.GetAdminAuditLogParams) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var filter AuditFilter
	if params.ActorId != nil {
		filter.ActorID = *params.ActorId
	}
	if params.Entity != nil {
		filter.Entity = *params.Entity
	}
	if params.Action != nil {
		filter.Action = *params.Action
	}
	if params.Limit != nil {
		lim := *params.Limit
		if lim < 1 {
			lim = 1
		} else if lim > 500 {
			lim = 500
		}
		filter.Limit = int32(lim) //nolint:gosec // clamped to [1, 500]
	}
	entries, err := h.svc.QueryAuditLog(c.Request.Context(), actor, filter, hashIP(c.ClientIP()))
	if err != nil {
		h.writeAdminError(c, err)
		return
	}
	if params.Format != nil && *params.Format == httpx.Csv {
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write([]string{"id", "actor_id", "actor_role", "action", "entity", "entity_id", "reason", "ip_hash", "prev_hash", "hash", "at"})
		for _, e := range entries {
			_ = w.Write([]string{
				strconv.FormatInt(e.ID, 10),
				e.ActorID.String(),
				e.ActorRole,
				e.Action,
				e.Entity,
				e.EntityID,
				e.Reason,
				e.IPHash,
				e.PrevHash,
				e.Hash,
				e.At.UTC().Format(time.RFC3339Nano),
			})
		}
		w.Flush()
		c.Header("Content-Disposition", "attachment; filename=audit-log.csv")
		c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
		return
	}

	out := make([]httpx.AuditLogEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, httpx.AuditLogEntry{
			Id:        e.ID,
			ActorId:   e.ActorID,
			ActorRole: e.ActorRole,
			Action:    e.Action,
			Entity:    e.Entity,
			EntityId:  e.EntityID,
			Reason:    e.Reason,
			IpHash:    e.IPHash,
			PrevHash:  e.PrevHash,
			Hash:      e.Hash,
			At:        e.At,
		})
	}
	c.JSON(http.StatusOK, httpx.AuditLogListResponse{Entries: out})
}

func (h *Handler) writeAdminError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "forbidden", "Access denied for your active role", nil)
	case errors.Is(err, ErrInvalidInput):
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
	case errors.Is(err, identity.ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "not_found", "User not found", nil)
	default:
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "An unexpected error occurred", nil)
	}
}

func hashIP(ip string) string {
	if ip == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(ip))
	return hex.EncodeToString(sum[:])
}
