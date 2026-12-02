-- +goose Up
CREATE TABLE IF NOT EXISTS care_assignments (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    client_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    room_id         UUID REFERENCES rooms(id),
    status          TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'ended', 'declined')),
    started_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    ended_at        TIMESTAMPTZ,
    end_reason      TEXT
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_care_assignments_one_active
    ON care_assignments (client_id) WHERE status = 'active';

CREATE TABLE IF NOT EXISTS match_suggestions (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    client_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    score           NUMERIC(6,2) NOT NULL DEFAULT 0,
    reasons         JSONB NOT NULL DEFAULT '[]'::jsonb,
    shown_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    chosen          BOOLEAN NOT NULL DEFAULT FALSE
);

-- +goose Down
DROP TABLE IF EXISTS match_suggestions;
DROP TABLE IF EXISTS care_assignments;
