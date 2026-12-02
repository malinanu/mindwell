package consent

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

// Handler exposes consent HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates a consent Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetConsentsDocuments(c *gin.Context, params httpx.GetConsentsDocumentsParams) {
	var kind, locale string
	if params.Kind != nil {
		kind = *params.Kind
	}
	if params.Locale != nil {
		locale = *params.Locale
	}
	docs, err := h.svc.ListLatestDocuments(c.Request.Context(), kind, locale)
	if err != nil {
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to load consent documents", nil)
		return
	}
	out := make([]httpx.ConsentDocument, 0, len(docs))
	for _, d := range docs {
		out = append(out, MapDocument(d))
	}
	c.JSON(http.StatusOK, httpx.ConsentDocumentListResponse{Documents: out})
}

func (h *Handler) PostConsents(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.AcceptConsentsRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.DocumentIds) == 0 {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "document_ids is required", nil)
		return
	}
	sum := sha256.Sum256([]byte(c.ClientIP()))
	ipHash := hex.EncodeToString(sum[:])

	st, err := h.svc.AcceptConsents(c.Request.Context(), actor.UserID, actor.ActiveRole, req.DocumentIds, ipHash)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.WriteError(c, http.StatusNotFound, "not_found", "Consent document not found", nil)
			return
		}
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to record consent", nil)
		return
	}
	c.JSON(http.StatusCreated, httpx.ConsentStatusResponse{
		Complete:     st.Complete,
		MissingKinds: nonNilSlice(st.MissingKinds),
	})
}

func (h *Handler) GetConsentsStatus(c *gin.Context, params httpx.GetConsentsStatusParams) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	locale := "en"
	if params.Locale != nil && *params.Locale != "" {
		locale = *params.Locale
	}
	st, err := h.svc.CheckStatus(c.Request.Context(), actor.UserID, locale)
	if err != nil {
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to check consent status", nil)
		return
	}
	c.JSON(http.StatusOK, httpx.ConsentStatusResponse{
		Complete:     st.Complete,
		MissingKinds: nonNilSlice(st.MissingKinds),
	})
}

// MapDocument converts a domain Document to the OpenAPI ConsentDocument model.
func MapDocument(d Document) httpx.ConsentDocument {
	return httpx.ConsentDocument{
		Id:          d.ID,
		Kind:        httpx.ConsentDocumentKind(d.Kind),
		Version:     int(d.Version),
		Locale:      httpx.ConsentDocumentLocale(d.Locale),
		Title:       d.Title,
		BodyMd:      d.BodyMD,
		EffectiveAt: d.EffectiveAt,
	}
}

func nonNilSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
