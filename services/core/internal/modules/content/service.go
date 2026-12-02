package content

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

var (
	ErrNotFound            = errors.New("article not found")
	ErrForbidden           = errors.New("forbidden for active role")
	ErrInvalidInput        = errors.New("invalid article input")
	ErrDuplicateSlugLocale = errors.New("article with slug and locale already exists")
)

// Article represents a localized mental health article (MW-WEL-01).
type Article struct {
	ID          uuid.UUID
	Slug        string
	Locale      string
	Title       string
	BodyMD      string
	Tags        []string
	PublishedAt *time.Time
}

// Service manages public and admin CMS articles.
type Service struct {
	store Store
	audit *audit.Writer
}

// NewService constructs a content Service. If store is nil, uses NewMemoryStore().
func NewService(store Store, auditWriter *audit.Writer) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	return &Service{store: store, audit: auditWriter}
}

func (s *Service) List(ctx context.Context, locale, tag string) ([]Article, error) {
	return s.store.ListPublished(ctx, strings.TrimSpace(locale), strings.TrimSpace(tag))
}

func (s *Service) GetBySlug(ctx context.Context, slug, locale string) (Article, error) {
	if strings.TrimSpace(locale) == "" {
		locale = "en"
	}
	return s.store.GetPublishedBySlug(ctx, strings.TrimSpace(slug), strings.TrimSpace(locale))
}

func (s *Service) AdminList(ctx context.Context, actor authz.Actor, locale, tag, status, ipHash string) ([]Article, error) {
	if !canManageContent(actor) {
		return nil, ErrForbidden
	}
	list, err := s.store.ListAll(ctx, strings.TrimSpace(locale), strings.TrimSpace(tag), strings.TrimSpace(status))
	if err != nil {
		return nil, err
	}
	s.recordAudit(ctx, actor, "content.article_list", "article", "all", "", ipHash)
	return list, nil
}

func (s *Service) CreateArticle(ctx context.Context, actor authz.Actor, slug, locale, title, bodyMD string, tags []string, publish bool, ipHash string) (Article, error) {
	if !canManageContent(actor) {
		return Article{}, ErrForbidden
	}
	slug = strings.TrimSpace(slug)
	locale = strings.TrimSpace(locale)
	title = strings.TrimSpace(title)
	if slug == "" || title == "" || strings.TrimSpace(bodyMD) == "" || !isValidLocale(locale) {
		return Article{}, ErrInvalidInput
	}
	var pub *time.Time
	if publish {
		now := time.Now().UTC()
		pub = &now
	}
	a, err := s.store.Create(ctx, slug, locale, title, bodyMD, normalizeTags(tags), pub)
	if err != nil {
		return Article{}, err
	}
	s.recordAudit(ctx, actor, "content.article_create", "article", a.ID.String(), slug+":"+locale, ipHash)
	return a, nil
}

func (s *Service) UpdateArticle(ctx context.Context, actor authz.Actor, id uuid.UUID, slug, locale, title, bodyMD string, tags []string, ipHash string) (Article, error) {
	if !canManageContent(actor) {
		return Article{}, ErrForbidden
	}
	slug = strings.TrimSpace(slug)
	locale = strings.TrimSpace(locale)
	title = strings.TrimSpace(title)
	if slug == "" || title == "" || strings.TrimSpace(bodyMD) == "" || !isValidLocale(locale) {
		return Article{}, ErrInvalidInput
	}
	a, err := s.store.Update(ctx, id, slug, locale, title, bodyMD, normalizeTags(tags))
	if err != nil {
		return Article{}, err
	}
	s.recordAudit(ctx, actor, "content.article_update", "article", a.ID.String(), slug+":"+locale, ipHash)
	return a, nil
}

func (s *Service) SetPublished(ctx context.Context, actor authz.Actor, id uuid.UUID, published bool, ipHash string) (Article, error) {
	if !canManageContent(actor) {
		return Article{}, ErrForbidden
	}
	a, err := s.store.SetPublished(ctx, id, published)
	if err != nil {
		return Article{}, err
	}
	action := "content.article_unpublish"
	if published {
		action = "content.article_publish"
	}
	s.recordAudit(ctx, actor, action, "article", a.ID.String(), a.Slug+":"+a.Locale, ipHash)
	return a, nil
}

func (s *Service) recordAudit(ctx context.Context, actor authz.Actor, action, entity, entityID, reason, ipHash string) {
	if s.audit == nil {
		return
	}
	_, _ = s.audit.Record(ctx, audit.Input{
		ActorID:   actor.UserID,
		ActorRole: string(actor.ActiveRole),
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		Reason:    reason,
		IPHash:    ipHash,
	})
}

func canManageContent(actor authz.Actor) bool {
	if !actor.HasStaffMFA() {
		return false
	}
	return actor.ActiveRole == authz.RoleOpsAdmin || actor.ActiveRole == authz.RoleSuperAdmin
}

func isValidLocale(loc string) bool {
	return loc == "en" || loc == "si" || loc == "ta"
}

func normalizeTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

// Handler exposes public and admin content HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates a content Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetArticles(c *gin.Context, params httpx.GetArticlesParams) {
	loc, tag := "", ""
	if params.Locale != nil {
		loc = string(*params.Locale)
	}
	if params.Tag != nil {
		tag = *params.Tag
	}
	list, err := h.svc.List(c.Request.Context(), loc, tag)
	if err != nil {
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to list articles", nil)
		return
	}
	out := make([]httpx.Article, 0, len(list))
	for _, a := range list {
		out = append(out, mapArticle(a))
	}
	c.JSON(http.StatusOK, httpx.ArticleListResponse{Articles: out})
}

func (h *Handler) GetArticleBySlug(c *gin.Context, slug string, params httpx.GetArticleBySlugParams) {
	loc := "en"
	if params.Locale != nil {
		loc = string(*params.Locale)
	}
	a, err := h.svc.GetBySlug(c.Request.Context(), slug, loc)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapArticle(a))
}

func (h *Handler) GetAdminArticles(c *gin.Context, params httpx.GetAdminArticlesParams) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	loc, tag, status := "", "", ""
	if params.Locale != nil {
		loc = string(*params.Locale)
	}
	if params.Tag != nil {
		tag = *params.Tag
	}
	if params.Status != nil {
		status = string(*params.Status)
	}
	list, err := h.svc.AdminList(c.Request.Context(), actor, loc, tag, status, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	out := make([]httpx.Article, 0, len(list))
	for _, a := range list {
		out = append(out, mapArticle(a))
	}
	c.JSON(http.StatusOK, httpx.ArticleListResponse{Articles: out})
}

func (h *Handler) PostAdminArticle(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	var tags []string
	if req.Tags != nil {
		tags = *req.Tags
	}
	publish := req.Publish != nil && *req.Publish
	a, err := h.svc.CreateArticle(c.Request.Context(), actor, req.Slug, string(req.Locale), req.Title, req.BodyMd, tags, publish, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapArticle(a))
}

func (h *Handler) PutAdminArticle(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	var tags []string
	if req.Tags != nil {
		tags = *req.Tags
	}
	a, err := h.svc.UpdateArticle(c.Request.Context(), actor, id, req.Slug, string(req.Locale), req.Title, req.BodyMd, tags, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapArticle(a))
}

func (h *Handler) PostAdminArticlePublish(c *gin.Context, id uuid.UUID) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.PublishArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	a, err := h.svc.SetPublished(c.Request.Context(), actor, id, req.Published, hashIP(c.ClientIP()))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, mapArticle(a))
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		httpx.WriteError(c, http.StatusForbidden, "forbidden", "Access denied", nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(c, http.StatusNotFound, "not_found", "Article not found", nil)
	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrDuplicateSlugLocale):
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
	default:
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "An unexpected error occurred", nil)
	}
}

func mapArticle(a Article) httpx.Article {
	return httpx.Article{
		Id: a.ID, Slug: a.Slug, Locale: a.Locale, Title: a.Title, BodyMd: a.BodyMD, Tags: a.Tags, PublishedAt: a.PublishedAt,
	}
}

func hashIP(ip string) string {
	if ip == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(ip))
	return hex.EncodeToString(sum[:])
}
