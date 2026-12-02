package notifications

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

// Handler exposes notification preference endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates a notifications Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetNotificationsPreferences(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	prefs, err := h.svc.GetPreferences(c.Request.Context(), actor.UserID)
	if err != nil {
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to load notification preferences", nil)
		return
	}
	c.JSON(http.StatusOK, mapPreferences(prefs))
}

func (h *Handler) PutNotificationsPreferences(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.NotificationPreferences
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	prefs, err := h.svc.UpdatePreferences(c.Request.Context(), Preferences{
		UserID:            actor.UserID,
		SMSEnabled:        req.SmsEnabled,
		EmailEnabled:      req.EmailEnabled,
		PushEnabled:       req.PushEnabled,
		QuietHoursEnabled: req.QuietHoursEnabled,
	})
	if err != nil {
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to update notification preferences", nil)
		return
	}
	c.JSON(http.StatusOK, mapPreferences(prefs))
}

func mapPreferences(p Preferences) httpx.NotificationPreferences {
	return httpx.NotificationPreferences{
		SmsEnabled:        p.SMSEnabled,
		EmailEnabled:      p.EmailEnabled,
		PushEnabled:       p.PushEnabled,
		QuietHoursEnabled: p.QuietHoursEnabled,
		CrisisLocked:      true,
		SecurityLocked:    true,
	}
}
