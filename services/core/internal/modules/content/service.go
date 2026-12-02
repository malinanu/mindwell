package content

import (
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

var ErrNotFound = errors.New("article not found")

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

// Service manages public articles.
type Service struct {
	mu       sync.Mutex
	articles map[string]Article
}

// NewService constructs a content Service seeded with starter tri-lingual articles.
func NewService() *Service {
	now := time.Now().UTC()
	s := &Service{articles: make(map[string]Article)}
	for _, a := range []Article{
		{
			ID: uuid.New(), Slug: "starting-therapy", Locale: "en",
			Title: "What to expect in your first therapy session",
			BodyMD: "Starting therapy is a practical step toward clarity and support.",
			Tags: []string{"getting-started", "mental-health"}, PublishedAt: &now,
		},
		{
			ID: uuid.New(), Slug: "starting-therapy", Locale: "si",
			Title: "ඔබේ පළමු උපදේශන සැසියෙන් බලාපොරොත්තු විය හැකි දේ",
			BodyMD: "මනෝ උපදේශනය ආරම්භ කිරීම ඔබේ මානසික සෞඛ්\u200dයය සඳහා වැදගත් පියවරකි.",
			Tags: []string{"getting-started"}, PublishedAt: &now,
		},
		{
			ID: uuid.New(), Slug: "starting-therapy", Locale: "ta",
			Title: "உங்கள் முதல் ஆலோசனை அமர்வில் எதிர்பார்க்க வேண்டியவை",
			BodyMD: "உளவியல் ஆலோசனை தொடங்குவது மனநலத்திற்கான முக்கியமான படியாகும்.",
			Tags: []string{"getting-started"}, PublishedAt: &now,
		},
	} {
		s.articles[a.Slug+":"+a.Locale] = a
	}
	return s
}

func (s *Service) List(locale, tag string) []Article {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Article
	for _, a := range s.articles {
		if a.PublishedAt == nil {
			continue
		}
		if locale != "" && a.Locale != locale {
			continue
		}
		if tag != "" && !hasTag(a.Tags, tag) {
			continue
		}
		out = append(out, a)
	}
	return out
}

func (s *Service) GetBySlug(slug, locale string) (Article, error) {
	if locale == "" {
		locale = "en"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if a, ok := s.articles[slug+":"+locale]; ok && a.PublishedAt != nil {
		return a, nil
	}
	return Article{}, ErrNotFound
}

func hasTag(tags []string, target string) bool {
	for _, t := range tags {
		if strings.EqualFold(t, target) {
			return true
		}
	}
	return false
}

// Handler exposes public content HTTP endpoints.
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
	list := h.svc.List(loc, tag)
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
	a, err := h.svc.GetBySlug(slug, loc)
	if err != nil {
		httpx.WriteError(c, http.StatusNotFound, "not_found", "Article not found", nil)
		return
	}
	c.JSON(http.StatusOK, mapArticle(a))
}

func mapArticle(a Article) httpx.Article {
	return httpx.Article{
		Id: a.ID, Slug: a.Slug, Locale: a.Locale, Title: a.Title, BodyMd: a.BodyMD, Tags: a.Tags, PublishedAt: a.PublishedAt,
	}
}
