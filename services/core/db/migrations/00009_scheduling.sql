-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE IF NOT EXISTS availability_rules (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    weekday         INT NOT NULL CHECK (weekday BETWEEN 0 AND 6),
    start_min       INT NOT NULL CHECK (start_min BETWEEN 0 AND 1439),
    end_min         INT NOT NULL CHECK (end_min BETWEEN 1 AND 1440 AND end_min > start_min),
    tz              TEXT NOT NULL DEFAULT 'Asia/Colombo',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS availability_exceptions (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    starts_at       TIMESTAMPTZ NOT NULL,
    ends_at         TIMESTAMPTZ NOT NULL CHECK (ends_at > starts_at),
    kind            TEXT NOT NULL CHECK (kind IN ('off', 'extra')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS appointments (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    client_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    interpreter_id  UUID REFERENCES users(id),
    starts_at       TIMESTAMPTZ NOT NULL,
    ends_at         TIMESTAMPTZ NOT NULL CHECK (ends_at > starts_at),
    modality        TEXT NOT NULL CHECK (modality IN ('live_chat', 'voice', 'video', 'sign_language')),
    status          TEXT NOT NULL DEFAULT 'booked' CHECK (status IN ('booked', 'completed', 'cancelled', 'no_show')),
    credit_entry_id UUID REFERENCES credit_ledger(id),
    idempotency_key TEXT UNIQUE,
    cancelled_by    UUID REFERENCES users(id),
    cancel_reason   TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    EXCLUDE USING gist (
        practitioner_id WITH =,
        tstzrange(starts_at, ends_at) WITH &&
    ) WHERE (status = 'booked')
);

CREATE INDEX IF NOT EXISTS idx_appointments_client ON appointments (client_id, starts_at DESC);
CREATE INDEX IF NOT EXISTS idx_appointments_prac ON appointments (practitioner_id, starts_at ASC);

-- +goose Down
DROP TABLE IF EXISTS appointments;
DROP TABLE IF EXISTS availability_exceptions;
DROP TABLE IF EXISTS availability_rules;
