-- name: ListPublishedArticles :many
SELECT id, slug, locale, title, body_md, tags, published_at, created_at
FROM articles
WHERE published_at IS NOT NULL
  AND ($1::text = '' OR locale = $1)
  AND ($2::text = '' OR $2 = ANY(tags))
ORDER BY published_at DESC, created_at DESC;

-- name: ListAllArticles :many
SELECT id, slug, locale, title, body_md, tags, published_at, created_at
FROM articles
WHERE ($1::text = '' OR locale = $1)
  AND ($2::text = '' OR $2 = ANY(tags))
  AND ($3::text = '' OR ($3 = 'published' AND published_at IS NOT NULL) OR ($3 = 'draft' AND published_at IS NULL))
ORDER BY created_at DESC;

-- name: GetPublishedArticleBySlug :one
SELECT id, slug, locale, title, body_md, tags, published_at, created_at
FROM articles
WHERE slug = $1 AND locale = $2 AND published_at IS NOT NULL;

-- name: GetArticleByID :one
SELECT id, slug, locale, title, body_md, tags, published_at, created_at
FROM articles
WHERE id = $1;

-- name: CreateArticle :one
INSERT INTO articles (slug, locale, title, body_md, tags, published_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, slug, locale, title, body_md, tags, published_at, created_at;

-- name: UpdateArticle :one
UPDATE articles
SET slug = $2,
    locale = $3,
    title = $4,
    body_md = $5,
    tags = $6
WHERE id = $1
RETURNING id, slug, locale, title, body_md, tags, published_at, created_at;

-- name: SetArticlePublished :one
UPDATE articles
SET published_at = CASE WHEN $2::boolean THEN COALESCE(published_at, now()) ELSE NULL END
WHERE id = $1
RETURNING id, slug, locale, title, body_md, tags, published_at, created_at;
