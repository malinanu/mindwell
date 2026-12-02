package practitioners

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/clamav"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

// Handler exposes public, practitioner, and verification HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates a practitioners Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetPractitioners(c *gin.Context, params httpx.GetPractitionersParams) {
	var filter DirectoryFilter
	if params.Q != nil {
		filter.Query = *params.Q
	}
	if params.Language != nil {
		filter.Language = *params.Language
	}
	if params.Specialty != nil {
		filter.Specialty = *params.Specialty
	}
	if params.Modality != nil {
		filter.Modality = *params.Modality
	}
	if params.Tier != nil {
		filter.Tier = string(*params.Tier)
	}
	if params.Clinical != nil {
		filter.Clinical = params.Clinical
	}
	list, err := h.svc.SearchDirectory(c.Request.Context(), filter)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.PractitionerListResponse{Practitioners: mapProfiles(list)})
}

func (h *Handler) GetPractitionerById(c *gin.Context, id uuid.UUID) {
	p, err := h.svc.GetPublicProfile(c.Request.Context(), id)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapProfileOut(p))
}

func (h *Handler) PostPractitionerApply(c *gin.Context) {
	h.upsertOwnProfile(c, http.StatusCreated)
}

func (h *Handler) PutPractitionerProfile(c *gin.Context) {
	h.upsertOwnProfile(c, http.StatusOK)
}

func (h *Handler) upsertOwnProfile(c *gin.Context, statusCode int) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.PractitionerApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	capVal := int32(20)
	if req.Capacity != nil {
		capVal = int32(*req.Capacity) //nolint:gosec // bounded capacity
	}
	prof, err := h.svc.Apply(c.Request.Context(), actor, Profile{
		DisplayName:     req.DisplayName,
		Category:        string(req.Category),
		IsClinical:      req.IsClinical,
		Tier:            string(req.Tier),
		YearsExperience: int32(req.YearsExperience), //nolint:gosec // bounded years
		Capacity:        capVal,
		Languages:       req.Languages,
		Specialties:     req.Specialties,
		Modalities:      req.Modalities,
		BioByLocale:     req.BioByLocale,
	}, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(statusCode, mapProfileOut(prof))
}

func (h *Handler) PostPractitionerCredentials(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.UploadCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	cred, err := h.svc.UploadCredential(c.Request.Context(), actor, req.Type, req.Issuer, req.Number, req.Filename, req.ContentBase64, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, httpx.PractitionerCredential{
		Id:             cred.ID,
		PractitionerId: cred.PractitionerID,
		Type:           cred.Type,
		Issuer:         cred.Issuer,
		FileKey:        cred.FileKey,
		CreatedAt:      cred.CreatedAt,
	})
}

func (h *Handler) GetAdminPractitioners(c *gin.Context, params httpx.GetAdminPractitionersParams) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	status := ""
	if params.Status != nil {
		status = string(*params.Status)
	}
	list, err := h.svc.ListForVerification(c.Request.Context(), actor, status)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.PractitionerListResponse{Practitioners: mapProfiles(list)})
}

func (h *Handler) PostAdminPractitionerApprove(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.ApprovePractitionerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	notes := ""
	if req.Notes != nil {
		notes = *req.Notes
	}
	prof, err := h.svc.Approve(c.Request.Context(), actor, id, string(req.Tier), int32(req.ReviewScore), req.BackgroundClear, notes, hashIP(c.ClientIP())) //nolint:gosec // score 0..100
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapProfileOut(prof))
}

func (h *Handler) PostAdminPractitionerReject(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.RejectPractitionerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	prof, err := h.svc.Reject(c.Request.Context(), actor, id, req.Reason, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapProfileOut(prof))
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "forbidden", "Access denied", nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "not_found", "Practitioner not found", nil)
	case errors.Is(err, clamav.ErrInfected):
		httpx.WriteError(c, http.StatusUnprocessableEntity, "infected_file", "Uploaded file failed antivirus scan", nil)
	case errors.Is(err, ErrAgreementRequired), errors.Is(err, ErrBackgroundCheck), errors.Is(err, ErrInvalidInput):
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
	default:
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "An unexpected error occurred", nil)
	}
}

func mapProfiles(in []Profile) []httpx.PractitionerProfile {
	out := make([]httpx.PractitionerProfile, 0, len(in))
	for _, p := range in {
		out = append(out, mapProfileOut(p))
	}
	return out
}

func mapProfileOut(p Profile) httpx.PractitionerProfile {
	return httpx.PractitionerProfile{
		Id:              p.UserID,
		DisplayName:     p.DisplayName,
		Category:        httpx.PractitionerProfileCategory(p.Category),
		IsClinical:      p.IsClinical,
		Tier:            httpx.PractitionerProfileTier(p.Tier),
		YearsExperience: int(p.YearsExperience),
		Status:          httpx.PractitionerProfileStatus(p.Status),
		Languages:       nonNil(p.Languages),
		Specialties:     nonNil(p.Specialties),
		Modalities:      nonNil(p.Modalities),
		BioByLocale:     p.BioByLocale,
		Capacity:        int(p.Capacity),
	}
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func hashIP(ip string) string {
	if ip == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(ip))
	return hex.EncodeToString(sum[:])
}
