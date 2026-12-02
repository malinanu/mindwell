package entitlements

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

// Handler exposes credit balance and ledger endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates an entitlements Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetCreditsBalance(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	bal := h.svc.GetBalance(c.Request.Context(), "user", actor.UserID)
	c.JSON(http.StatusOK, httpx.CreditBalanceResponse{
		Total:    bal.Total,
		ByTier:   bal.ByTier,
		BySource: bal.BySource,
	})
}

func (h *Handler) GetCreditsLedger(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	entries := h.svc.ListLedger(c.Request.Context(), "user", actor.UserID)
	out := make([]httpx.CreditLedgerEntry, 0, len(entries))
	for _, e := range entries {
		ref := e.RefID
		out = append(out, httpx.CreditLedgerEntry{
			Id:        e.ID,
			Delta:     e.Delta,
			Source:    e.Source,
			MaxTier:   e.MaxTier,
			Reason:    e.Reason,
			RefId:     &ref,
			CreatedAt: e.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, httpx.CreditLedgerResponse{Entries: out})
}
