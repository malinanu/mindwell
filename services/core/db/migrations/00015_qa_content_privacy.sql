-- +goose Up
CREATE TABLE IF NOT EXISTS session_feedback (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    appointment_id  UUID NOT NULL UNIQUE REFERENCES appointments(id) ON DELETE CASCADE,
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    rating          INT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment         TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS articles (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    slug         TEXT NOT NULL,
    locale       TEXT NOT NULL CHECK (locale IN ('en', 'si', 'ta')),
    title        TEXT NOT NULL,
    body_md      TEXT NOT NULL,
    tags         TEXT[] NOT NULL DEFAULT '{}',
    published_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (slug, locale)
);

CREATE TABLE IF NOT EXISTS data_requests (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind         TEXT NOT NULL CHECK (kind IN ('access', 'correction', 'erasure', 'withdrawal')),
    status       TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'rejected')),
    details      TEXT NOT NULL DEFAULT '',
    due_at       TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS data_requests;
DROP TABLE IF EXISTS articles;
DROP TABLE IF EXISTS session_feedback;
