package content

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db/sqlcgen"
)

// Store abstracts persistence for localized articles.
type Store interface {
	ListPublished(ctx context.Context, locale, tag string) ([]Article, error)
	ListAll(ctx context.Context, locale, tag, status string) ([]Article, error)
	GetPublishedBySlug(ctx context.Context, slug, locale string) (Article, error)
	GetByID(ctx context.Context, id uuid.UUID) (Article, error)
	Create(ctx context.Context, slug, locale, title, bodyMD string, tags []string, publishedAt *time.Time) (Article, error)
	Update(ctx context.Context, id uuid.UUID, slug, locale, title, bodyMD string, tags []string) (Article, error)
	SetPublished(ctx context.Context, id uuid.UUID, published bool) (Article, error)
}

// PGStore implements Store using sqlcgen.Querier.
type PGStore struct {
	q sqlcgen.Querier
}

// NewPGStore creates a PostgreSQL-backed content Store.
func NewPGStore(q sqlcgen.Querier) *PGStore {
	return &PGStore{q: q}
}

func (s *PGStore) ListPublished(ctx context.Context, locale, tag string) ([]Article, error) {
	rows, err := s.q.ListPublishedArticles(ctx, sqlcgen.ListPublishedArticlesParams{
		Column1: locale,
		Column2: tag,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Article, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapSQLArticle(r))
	}
	return out, nil
}

func (s *PGStore) ListAll(ctx context.Context, locale, tag, status string) ([]Article, error) {
	rows, err := s.q.ListAllArticles(ctx, sqlcgen.ListAllArticlesParams{
		Column1: locale,
		Column2: tag,
		Column3: status,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Article, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapSQLArticle(r))
	}
	return out, nil
}

func (s *PGStore) GetPublishedBySlug(ctx context.Context, slug, locale string) (Article, error) {
	row, err := s.q.GetPublishedArticleBySlug(ctx, sqlcgen.GetPublishedArticleBySlugParams{
		Slug:   slug,
		Locale: locale,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Article{}, ErrNotFound
	}
	if err != nil {
		return Article{}, err
	}
	return mapSQLArticle(row), nil
}

func (s *PGStore) GetByID(ctx context.Context, id uuid.UUID) (Article, error) {
	row, err := s.q.GetArticleByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Article{}, ErrNotFound
	}
	if err != nil {
		return Article{}, err
	}
	return mapSQLArticle(row), nil
}

func (s *PGStore) Create(ctx context.Context, slug, locale, title, bodyMD string, tags []string, publishedAt *time.Time) (Article, error) {
	if tags == nil {
		tags = []string{}
	}
	var pgPub pgtype.Timestamptz
	if publishedAt != nil {
		pgPub = pgtype.Timestamptz{Time: *publishedAt, Valid: true}
	}
	row, err := s.q.CreateArticle(ctx, sqlcgen.CreateArticleParams{
		Slug:        slug,
		Locale:      locale,
		Title:       title,
		BodyMd:      bodyMD,
		Tags:        tags,
		PublishedAt: pgPub,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return Article{}, ErrDuplicateSlugLocale
		}
		return Article{}, err
	}
	return mapSQLArticle(row), nil
}

func (s *PGStore) Update(ctx context.Context, id uuid.UUID, slug, locale, title, bodyMD string, tags []string) (Article, error) {
	if tags == nil {
		tags = []string{}
	}
	row, err := s.q.UpdateArticle(ctx, sqlcgen.UpdateArticleParams{
		ID:     id,
		Slug:   slug,
		Locale: locale,
		Title:  title,
		BodyMd: bodyMD,
		Tags:   tags,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Article{}, ErrNotFound
	}
	if err != nil {
		if isUniqueViolation(err) {
			return Article{}, ErrDuplicateSlugLocale
		}
		return Article{}, err
	}
	return mapSQLArticle(row), nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (s *PGStore) SetPublished(ctx context.Context, id uuid.UUID, published bool) (Article, error) {
	row, err := s.q.SetArticlePublished(ctx, sqlcgen.SetArticlePublishedParams{
		ID:      id,
		Column2: published,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Article{}, ErrNotFound
	}
	if err != nil {
		return Article{}, err
	}
	return mapSQLArticle(row), nil
}

func mapSQLArticle(a sqlcgen.Article) Article {
	var pub *time.Time
	if a.PublishedAt.Valid {
		t := a.PublishedAt.Time
		pub = &t
	}
	tags := a.Tags
	if tags == nil {
		tags = []string{}
	}
	return Article{
		ID:          a.ID,
		Slug:        a.Slug,
		Locale:      a.Locale,
		Title:       a.Title,
		BodyMD:      a.BodyMd,
		Tags:        tags,
		PublishedAt: pub,
	}
}

// MemoryStore is an in-memory fallback Store for unit tests.
type MemoryStore struct {
	mu       sync.Mutex
	articles map[uuid.UUID]Article
}

// NewMemoryStore constructs a MemoryStore seeded with starter tri-lingual articles.
func NewMemoryStore() *MemoryStore {
	now := time.Now().UTC()
	ms := &MemoryStore{articles: make(map[uuid.UUID]Article)}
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
		ms.articles[a.ID] = a
	}
	return ms
}

func (m *MemoryStore) ListPublished(_ context.Context, locale, tag string) ([]Article, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Article
	for _, a := range m.articles {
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
	return out, nil
}

func (m *MemoryStore) ListAll(_ context.Context, locale, tag, status string) ([]Article, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Article
	for _, a := range m.articles {
		if locale != "" && a.Locale != locale {
			continue
		}
		if tag != "" && !hasTag(a.Tags, tag) {
			continue
		}
		if status == "published" && a.PublishedAt == nil {
			continue
		}
		if status == "draft" && a.PublishedAt != nil {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}

func (m *MemoryStore) GetPublishedBySlug(_ context.Context, slug, locale string) (Article, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.articles {
		if a.Slug == slug && a.Locale == locale && a.PublishedAt != nil {
			return a, nil
		}
	}
	return Article{}, ErrNotFound
}

func (m *MemoryStore) GetByID(_ context.Context, id uuid.UUID) (Article, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.articles[id]
	if !ok {
		return Article{}, ErrNotFound
	}
	return a, nil
}

func (m *MemoryStore) Create(_ context.Context, slug, locale, title, bodyMD string, tags []string, publishedAt *time.Time) (Article, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.articles {
		if existing.Slug == slug && existing.Locale == locale {
			return Article{}, ErrDuplicateSlugLocale
		}
	}
	if tags == nil {
		tags = []string{}
	}
	a := Article{
		ID:          uuid.New(),
		Slug:        slug,
		Locale:      locale,
		Title:       title,
		BodyMD:      bodyMD,
		Tags:        tags,
		PublishedAt: publishedAt,
	}
	m.articles[a.ID] = a
	return a, nil
}

func (m *MemoryStore) Update(_ context.Context, id uuid.UUID, slug, locale, title, bodyMD string, tags []string) (Article, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.articles[id]
	if !ok {
		return Article{}, ErrNotFound
	}
	for otherID, existing := range m.articles {
		if otherID != id && existing.Slug == slug && existing.Locale == locale {
			return Article{}, ErrDuplicateSlugLocale
		}
	}
	if tags == nil {
		tags = []string{}
	}
	a.Slug = slug
	a.Locale = locale
	a.Title = title
	a.BodyMD = bodyMD
	a.Tags = tags
	m.articles[id] = a
	return a, nil
}

func (m *MemoryStore) SetPublished(_ context.Context, id uuid.UUID, published bool) (Article, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.articles[id]
	if !ok {
		return Article{}, ErrNotFound
	}
	if published {
		if a.PublishedAt == nil {
			now := time.Now().UTC()
			a.PublishedAt = &now
		}
	} else {
		a.PublishedAt = nil
	}
	m.articles[id] = a
	return a, nil
}

func hasTag(tags []string, target string) bool {
	for _, t := range tags {
		if strings.EqualFold(t, target) {
			return true
		}
	}
	return false
}
