package matching

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

// IntakeReader reads the client's latest intake preferences and risk level for matching.
type IntakeReader interface {
	LatestPreferences(ctx context.Context, actor authz.Actor, ipHash string) (ClientPreferences, error)
}

// Handler exposes matching and assignment HTTP endpoints.
type Handler struct {
	svc    *Service
	intake IntakeReader
}

// NewHandler creates a matching Handler.
func NewHandler(svc *Service, intake ...IntakeReader) *Handler {
	var reader IntakeReader
	if len(intake) > 0 {
		reader = intake[0]
	}
	return &Handler{svc: svc, intake: reader}
}

func (h *Handler) GetMatchingSuggestions(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var prefs ClientPreferences
	if h.intake != nil {
		if p, err := h.intake.LatestPreferences(c.Request.Context(), actor, hashIP(c.ClientIP())); err == nil {
			prefs = p
		}
	}
	suggestions, err := h.svc.Suggest(c.Request.Context(), prefs)
	if err != nil {
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to compute matches", nil)
		return
	}
	out := make([]httpx.MatchSuggestion, 0, len(suggestions))
	for _, s := range suggestions {
		reasons := s.Reasons
		if reasons == nil {
			reasons = []string{}
		}
		langs := s.Practitioner.Languages
		if langs == nil {
			langs = []string{}
		}
		specs := s.Practitioner.Specialties
		if specs == nil {
			specs = []string{}
		}
		mods := s.Practitioner.Modalities
		if mods == nil {
			mods = []string{}
		}
		out = append(out, httpx.MatchSuggestion{
			Score:   float32(s.Score),
			Reasons: reasons,
			Practitioner: httpx.PractitionerProfile{
				Id:              s.Practitioner.UserID,
				DisplayName:     s.Practitioner.DisplayName,
				Category:        httpx.PractitionerProfileCategory(s.Practitioner.Category),
				IsClinical:      s.Practitioner.IsClinical,
				Tier:            httpx.PractitionerProfileTier(s.Practitioner.Tier),
				YearsExperience: int(s.Practitioner.YearsExperience),
				Status:          httpx.PractitionerProfileStatus(s.Practitioner.Status),
				Languages:       langs,
				Specialties:     specs,
				Modalities:      mods,
				BioByLocale:     s.Practitioner.BioByLocale,
				Capacity:        int(s.Practitioner.Capacity),
			},
		})
	}
	c.JSON(http.StatusOK, httpx.MatchSuggestionListResponse{Suggestions: out})
}

func (h *Handler) PostMatchingChoose(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.ChooseMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	ipHash := hashIP(c.ClientIP())
	riskLevel := 0
	if h.intake != nil {
		if p, err := h.intake.LatestPreferences(c.Request.Context(), actor, ipHash); err == nil {
			riskLevel = p.RiskLevel
		}
	}
	assign, err := h.svc.Choose(c.Request.Context(), actor, req.PractitionerId, riskLevel, ipHash)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapAssignment(assign))
}

func (h *Handler) PostMatchingSwitch(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.SwitchMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	ipHash := hashIP(c.ClientIP())
	riskLevel := 0
	if h.intake != nil {
		if p, err := h.intake.LatestPreferences(c.Request.Context(), actor, ipHash); err == nil {
			riskLevel = p.RiskLevel
		}
	}
	assign, err := h.svc.Switch(c.Request.Context(), actor, req.NewPractitionerId, req.Reason, riskLevel, ipHash)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapAssignment(assign))
}

func (h *Handler) PostAdminAssignmentReassign(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.ReassignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	assign, err := h.svc.AdminReassign(c.Request.Context(), actor, id, req.NewPractitionerId, req.Reason, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapAssignment(assign))
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "forbidden", "Access denied", nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "not_found", "Assignment not found", nil)
	case errors.Is(err, ErrClinicalOnly), errors.Is(err, ErrNoCapacity):
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
	default:
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "An unexpected error occurred", nil)
	}
}

func mapAssignment(a CareAssignment) httpx.CareAssignment {
	return httpx.CareAssignment{
		Id:             a.ID,
		ClientId:       a.ClientID,
		PractitionerId: a.PractitionerID,
		RoomId:         a.RoomID,
		Status:         a.Status,
		StartedAt:      a.StartedAt,
	}
}

func hashIP(ip string) string {
	if ip == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(ip))
	return hex.EncodeToString(sum[:])
}
