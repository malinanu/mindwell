-- +goose Up
CREATE TABLE IF NOT EXISTS practitioner_profiles (
    user_id          UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    display_name     TEXT NOT NULL,
    category         TEXT NOT NULL CHECK (category IN ('psychiatrist', 'clinical_psychologist', 'counsellor', 'social_worker', 'life_coach', 'mentor', 'religious_counsellor', 'interpreter')),
    is_clinical      BOOLEAN NOT NULL DEFAULT FALSE,
    tier             TEXT NOT NULL DEFAULT 'associate' CHECK (tier IN ('associate', 'senior', 'consultant')),
    bio_by_locale    JSONB NOT NULL DEFAULT '{}'::jsonb,
    years_experience INT NOT NULL DEFAULT 0,
    capacity         INT NOT NULL DEFAULT 20,
    status           TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'pending_review', 'active', 'rejected', 'suspended')),
    reject_reason    TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_practitioner_display_trgm ON practitioner_profiles USING gin (display_name gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_practitioner_status ON practitioner_profiles (status, is_clinical, tier);

CREATE TABLE IF NOT EXISTS practitioner_credentials (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    type            TEXT NOT NULL,
    issuer          TEXT NOT NULL,
    number_enc      BYTEA NOT NULL,
    file_key        TEXT NOT NULL,
    expires_at      TIMESTAMPTZ,
    verified_by     UUID REFERENCES users(id),
    verified_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS practitioner_languages (
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    code            TEXT NOT NULL,
    PRIMARY KEY (practitioner_id, code)
);

CREATE TABLE IF NOT EXISTS practitioner_specialties (
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    code            TEXT NOT NULL,
    PRIMARY KEY (practitioner_id, code)
);

CREATE TABLE IF NOT EXISTS practitioner_modalities (
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    code            TEXT NOT NULL,
    PRIMARY KEY (practitioner_id, code)
);

CREATE TABLE IF NOT EXISTS practitioner_reviews (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    kind            TEXT NOT NULL CHECK (kind IN ('initial', 'quarterly')),
    score           INT NOT NULL,
    notes           TEXT NOT NULL DEFAULT '',
    reviewer_id     UUID NOT NULL REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS practitioner_reviews;
DROP TABLE IF EXISTS practitioner_modalities;
DROP TABLE IF EXISTS practitioner_specialties;
DROP TABLE IF EXISTS practitioner_languages;
DROP TABLE IF EXISTS practitioner_credentials;
DROP TABLE IF EXISTS practitioner_profiles;
