-- +goose Up
CREATE TABLE IF NOT EXISTS intake_forms (
    version    INT PRIMARY KEY,
    schema     JSONB NOT NULL,
    published_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS intake_responses (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    version      INT NOT NULL REFERENCES intake_forms(version),
    answers_enc  BYTEA NOT NULL,
    risk_level   INT NOT NULL DEFAULT 0 CHECK (risk_level BETWEEN 0 AND 3),
    status       TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'submitted')),
    submitted_at TIMESTAMPTZ,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_intake_responses_user ON intake_responses (user_id, updated_at DESC);

-- +goose Down
DROP TABLE IF EXISTS intake_responses;
DROP TABLE IF EXISTS intake_forms;
