-- +goose Up
CREATE TABLE IF NOT EXISTS organizations (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    kind            TEXT NOT NULL CHECK (kind IN ('corporate', 'ngo', 'insurer')),
    name            TEXT NOT NULL,
    billing_contact TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS org_programs (
    id                 UUID PRIMARY KEY DEFAULT uuidv7(),
    org_id             UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    credits_per_member INT NOT NULL CHECK (credits_per_member > 0),
    period_days        INT NOT NULL DEFAULT 30,
    tier_cap           TEXT NOT NULL CHECK (tier_cap IN ('associate', 'senior', 'consultant')),
    eligibility_mode   TEXT NOT NULL CHECK (eligibility_mode IN ('email_domain', 'code', 'list', 'member_id')),
    budget_cap_cents   BIGINT NOT NULL DEFAULT 0,
    spent_cents        BIGINT NOT NULL DEFAULT 0,
    starts_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    ends_at            TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS org_access_codes (
    code       TEXT PRIMARY KEY,
    program_id UUID NOT NULL REFERENCES org_programs(id) ON DELETE CASCADE,
    max_uses   INT NOT NULL DEFAULT 1,
    used_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS org_eligibility_hashes (
    program_id UUID NOT NULL REFERENCES org_programs(id) ON DELETE CASCADE,
    id_bidx    TEXT NOT NULL,
    PRIMARY KEY (program_id, id_bidx)
);

CREATE TABLE IF NOT EXISTS org_enrollments (
    program_id  UUID NOT NULL REFERENCES org_programs(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    enrolled_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at  TIMESTAMPTZ,
    PRIMARY KEY (program_id, user_id)
);

CREATE TABLE IF NOT EXISTS guided_programs (
    id         UUID PRIMARY KEY DEFAULT uuidv7(),
    slug       TEXT NOT NULL UNIQUE,
    locale     TEXT NOT NULL CHECK (locale IN ('en', 'si', 'ta')),
    title      TEXT NOT NULL,
    steps      JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS guided_progress (
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    program_id     UUID NOT NULL REFERENCES guided_programs(id) ON DELETE CASCADE,
    completed_step INT NOT NULL DEFAULT 0,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, program_id)
);

CREATE TABLE IF NOT EXISTS group_sessions (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    title           TEXT NOT NULL,
    facilitator_id  UUID NOT NULL REFERENCES practitioner_profiles(user_id),
    starts_at       TIMESTAMPTZ NOT NULL,
    max_participants INT NOT NULL DEFAULT 12,
    status          TEXT NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'live', 'ended'))
);

-- +goose Down
DROP TABLE IF EXISTS group_sessions;
DROP TABLE IF EXISTS guided_progress;
DROP TABLE IF EXISTS guided_programs;
DROP TABLE IF EXISTS org_enrollments;
DROP TABLE IF EXISTS org_eligibility_hashes;
DROP TABLE IF EXISTS org_access_codes;
DROP TABLE IF EXISTS org_programs;
DROP TABLE IF EXISTS organizations;
