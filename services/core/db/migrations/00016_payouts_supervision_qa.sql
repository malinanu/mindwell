-- +goose Up
CREATE TABLE IF NOT EXISTS practitioner_bank_details (
    practitioner_id UUID PRIMARY KEY REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    details_enc     BYTEA NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payout_periods (
    id          UUID PRIMARY KEY DEFAULT uuidv7(),
    period_key  TEXT NOT NULL UNIQUE,
    status      TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'approved', 'exported')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payout_items (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    period_id       UUID NOT NULL REFERENCES payout_periods(id) ON DELETE CASCADE,
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    appointment_id  UUID NOT NULL REFERENCES appointments(id),
    gross_cents     BIGINT NOT NULL,
    share_pct       INT NOT NULL,
    net_cents       BIGINT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'pending'
);

CREATE TABLE IF NOT EXISTS supervision_links (
    supervisor_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    active          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (supervisor_id, practitioner_id)
);

CREATE TABLE IF NOT EXISTS supervision_sessions (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    supervisor_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    held_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    notes_enc       BYTEA NOT NULL
);

CREATE TABLE IF NOT EXISTS qa_audits (
    id             UUID PRIMARY KEY DEFAULT uuidv7(),
    appointment_id UUID NOT NULL REFERENCES appointments(id) ON DELETE CASCADE,
    auditor_id     UUID NOT NULL REFERENCES users(id),
    rubric         JSONB NOT NULL DEFAULT '{}'::jsonb,
    score          INT NOT NULL CHECK (score BETWEEN 0 AND 100),
    findings_enc   BYTEA NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS complaints (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    client_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id),
    summary         TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'in_review', 'resolved')),
    outcome         TEXT,
    due_at          TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS complaints;
DROP TABLE IF EXISTS qa_audits;
DROP TABLE IF EXISTS supervision_sessions;
DROP TABLE IF EXISTS supervision_links;
DROP TABLE IF EXISTS payout_items;
DROP TABLE IF EXISTS payout_periods;
DROP TABLE IF EXISTS practitioner_bank_details;
