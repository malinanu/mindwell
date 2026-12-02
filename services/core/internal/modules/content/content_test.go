package content

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db/sqlcgen"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

func TestCMSArticleLifecycleAndRBAC(t *testing.T) {
	ctx := context.Background()
	auditStore := audit.NewMemoryStore()
	svc := NewService(NewMemoryStore(), audit.NewWriter(auditStore))

	clientActor := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleClient}
	opsNoMFA := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOpsAdmin, MFAVerified: false}
	opsActor := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOpsAdmin, MFAVerified: true}

	// RBAC: client and ops without MFA are forbidden
	if _, err := svc.CreateArticle(ctx, clientActor, "sleep-hygiene", "en", "Sleep", "Body", nil, false, "ip1"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for client, got %v", err)
	}
	if _, err := svc.AdminList(ctx, opsNoMFA, "", "", "", "ip1"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden without MFA, got %v", err)
	}

	// Create draft
	draft, err := svc.CreateArticle(ctx, opsActor, "sleep-hygiene", "en", "Healthy Sleep", "# Sleep\nRest well.", []string{"sleep"}, false, "ip1")
	if err != nil {
		t.Fatalf("CreateArticle: %v", err)
	}
	if draft.PublishedAt != nil {
		t.Fatalf("expected draft PublishedAt to be nil")
	}

	// Draft must NOT appear in public GetBySlug
	if _, err := svc.GetBySlug(ctx, "sleep-hygiene", "en"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for unpublished draft, got %v", err)
	}

	// Duplicate slug+locale rejected
	if _, err := svc.CreateArticle(ctx, opsActor, "sleep-hygiene", "en", "Dup", "Dup body", nil, false, "ip1"); !errors.Is(err, ErrDuplicateSlugLocale) {
		t.Fatalf("expected ErrDuplicateSlugLocale, got %v", err)
	}

	// Publish -> now visible publicly
	pub, err := svc.SetPublished(ctx, opsActor, draft.ID, true, "ip1")
	if err != nil || pub.PublishedAt == nil {
		t.Fatalf("SetPublished(true): %+v err=%v", pub, err)
	}
	got, err := svc.GetBySlug(ctx, "sleep-hygiene", "en")
	if err != nil || got.Title != "Healthy Sleep" {
		t.Fatalf("GetBySlug after publish: %+v err=%v", got, err)
	}

	// Update
	upd, err := svc.UpdateArticle(ctx, opsActor, draft.ID, "sleep-hygiene", "en", "Better Sleep", "## Updated", []string{"sleep", "wellness"}, "ip1")
	if err != nil || upd.Title != "Better Sleep" || len(upd.Tags) != 2 {
		t.Fatalf("UpdateArticle: %+v err=%v", upd, err)
	}

	// Unpublish -> hidden again
	unpub, err := svc.SetPublished(ctx, opsActor, draft.ID, false, "ip1")
	if err != nil || unpub.PublishedAt != nil {
		t.Fatalf("SetPublished(false): %+v err=%v", unpub, err)
	}
	if _, err := svc.GetBySlug(ctx, "sleep-hygiene", "en"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after unpublish, got %v", err)
	}

	// AdminList filters by status=draft
	drafts, err := svc.AdminList(ctx, opsActor, "en", "", "draft", "ip1")
	if err != nil || len(drafts) != 1 || drafts[0].ID != draft.ID {
		t.Fatalf("expected 1 draft, got %+v err=%v", drafts, err)
	}
}

func TestCMSHandlerEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := NewService(NewMemoryStore(), audit.NewWriter(audit.NewMemoryStore()))
	h := NewHandler(svc)
	opsActor := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleSuperAdmin, MFAVerified: true}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("mw_actor", opsActor)
		c.Next()
	})
	r.POST("/v1/admin/articles", h.PostAdminArticle)
	r.GET("/v1/articles", func(c *gin.Context) {
		var loc *httpx.GetArticlesParamsLocale
		if q := c.Query("locale"); q != "" {
			v := httpx.GetArticlesParamsLocale(q)
			loc = &v
		}
		h.GetArticles(c, httpx.GetArticlesParams{Locale: loc})
	})

	// POST /v1/admin/articles
	body, _ := json.Marshal(map[string]any{
		"slug":    "mindful-breathing",
		"locale":  "si",
		"title":   "සිහියෙන් හුස්ම ගැනීම",
		"body_md": "## පියවර\nසෙමින් හුස්ම ගන්න.",
		"tags":    []string{"breathing"},
		"publish": true,
	})
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/admin/articles", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /admin/articles = %d: %s", w.Code, w.Body.String())
	}

	// GET /v1/articles?locale=si
	req2 := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/articles?locale=si", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("GET /articles = %d: %s", w2.Code, w2.Body.String())
	}
	var listResp httpx.ArticleListResponse
	if err := json.Unmarshal(w2.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(listResp.Articles) < 2 {
		t.Fatalf("expected >=2 si articles, got %d", len(listResp.Articles))
	}
}

type uniqueViolationQuerier struct {
	sqlcgen.Querier
}

func (uniqueViolationQuerier) CreateArticle(_ context.Context, _ sqlcgen.CreateArticleParams) (sqlcgen.Article, error) {
	return sqlcgen.Article{}, &pgconn.PgError{Code: "23505"}
}

func (uniqueViolationQuerier) UpdateArticle(_ context.Context, _ sqlcgen.UpdateArticleParams) (sqlcgen.Article, error) {
	return sqlcgen.Article{}, &pgconn.PgError{Code: "23505"}
}

func TestPGStoreUniqueViolationMappedToErrDuplicateSlugLocale(t *testing.T) {
	pg := NewPGStore(uniqueViolationQuerier{})
	ctx := context.Background()
	if _, err := pg.Create(ctx, "dup", "en", "Title", "Body", nil, nil); !errors.Is(err, ErrDuplicateSlugLocale) {
		t.Fatalf("expected ErrDuplicateSlugLocale on Create, got %v", err)
	}
	if _, err := pg.Update(ctx, uuid.New(), "dup", "en", "Title", "Body", nil); !errors.Is(err, ErrDuplicateSlugLocale) {
		t.Fatalf("expected ErrDuplicateSlugLocale on Update, got %v", err)
	}
}
