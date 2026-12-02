-- +goose Up
CREATE TABLE IF NOT EXISTS risk_flags (
    id               UUID PRIMARY KEY DEFAULT uuidv7(),
    client_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source           TEXT NOT NULL CHECK (source IN ('intake', 'keyword', 'practitioner', 'assessment')),
    level            INT NOT NULL CHECK (level BETWEEN 0 AND 3),
    status           TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'acknowledged', 'in_progress', 'closed')),
    assigned_to      UUID REFERENCES users(id),
    escalation_level INT NOT NULL DEFAULT 0,
    outcome          TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    acknowledged_at  TIMESTAMPTZ,
    closed_at        TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_risk_flags_status ON risk_flags (status, level DESC, created_at ASC);

CREATE TABLE IF NOT EXISTS crisis_events (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    client_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    flag_id      UUID NOT NULL REFERENCES risk_flags(id) ON DELETE CASCADE,
    actions      JSONB NOT NULL DEFAULT '[]'::jsonb,
    responder_id UUID REFERENCES users(id),
    opened_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    closed_at    TIMESTAMPTZ,
    outcome      TEXT
);

CREATE TABLE IF NOT EXISTS safety_plans (
    client_id  UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    body_enc   BYTEA NOT NULL,
    updated_by UUID NOT NULL REFERENCES users(id),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS emergency_contacts (
    id                 UUID PRIMARY KEY DEFAULT uuidv7(),
    client_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name_enc           BYTEA NOT NULL,
    phone_enc          BYTEA NOT NULL,
    relation           TEXT NOT NULL,
    consent_to_contact BOOLEAN NOT NULL DEFAULT FALSE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS oncall_roster (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    supervisor_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    priority_rank INT NOT NULL DEFAULT 1,
    active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS oncall_roster;
DROP TABLE IF EXISTS emergency_contacts;
DROP TABLE IF EXISTS safety_plans;
DROP TABLE IF EXISTS crisis_events;
DROP TABLE IF EXISTS risk_flags;
