package intake

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

// Handler exposes intake HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates an intake Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetIntakeForm(c *gin.Context, params httpx.GetIntakeFormParams) {
	loc := "en"
	if params.Locale != nil {
		loc = string(*params.Locale)
	}
	form := h.svc.GetForm(loc)
	qs := make([]httpx.IntakeQuestion, 0, len(form.Questions))
	for _, q := range form.Questions {
		var opts *[]string
		if len(q.Options) > 0 {
			cp := make([]string, len(q.Options))
			copy(cp, q.Options)
			opts = &cp
		}
		qs = append(qs, httpx.IntakeQuestion{
			Id:      q.ID,
			Kind:    q.Kind,
			Prompt:  q.Prompt,
			Options: opts,
		})
	}
	c.JSON(http.StatusOK, httpx.IntakeFormResponse{
		Version:   form.Version,
		Locale:    form.Locale,
		Questions: qs,
	})
}

func (h *Handler) PostIntakeResponses(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.SubmitIntakeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	locale := resolveRequestLocale(c)
	res, err := h.svc.SaveOrSubmit(c.Request.Context(), actor, req.Version, req.Submit, req.Answers, locale, hashIP(c.ClientIP()))
	if err != nil {
		if errors.Is(err, consent.ErrConsentRequired) {
			httpx.WriteError(c, http.StatusPreconditionRequired, "consent_required", err.Error(), nil)
			return
		}
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to save intake", nil)
		return
	}
	c.JSON(http.StatusCreated, mapResult(res))
}

func (h *Handler) GetIntakeResponsesLatest(c *gin.Context, params httpx.GetIntakeResponsesLatestParams) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	targetID := actor.UserID
	if params.ClientId != nil {
		targetID = *params.ClientId
	}
	res, err := h.svc.GetLatest(c.Request.Context(), actor, targetID, hashIP(c.ClientIP()))
	if err != nil {
		switch {
		case errors.Is(err, ErrForbidden):
			httpx.WriteError(c, http.StatusForbidden, "forbidden", err.Error(), nil)
		case errors.Is(err, ErrNotFound):
			httpx.WriteError(c, http.StatusNotFound, "not_found", "No intake response found", nil)
		default:
			httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to load intake", nil)
		}
		return
	}
	c.JSON(http.StatusOK, mapResult(res))
}

func mapResult(r DecryptedResult) httpx.IntakeResultResponse {
	return httpx.IntakeResultResponse{
		Id:        r.ID,
		Version:   r.Version,
		Status:    r.Status,
		RiskLevel: r.RiskLevel,
		Answers:   r.Answers,
		UpdatedAt: r.UpdatedAt,
	}
}

func resolveRequestLocale(c *gin.Context) string {
	for _, candidate := range []string{c.Query("locale"), c.GetHeader("Accept-Language")} {
		for _, part := range strings.Split(candidate, ",") {
			tag := strings.ToLower(strings.TrimSpace(strings.SplitN(part, ";", 2)[0]))
			base := strings.SplitN(tag, "-", 2)[0]
			switch base {
			case "en", "si", "ta":
				return base
			}
		}
	}
	return "en"
}

func hashIP(ip string) string {
	if ip == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(ip))
	return hex.EncodeToString(sum[:])
}
