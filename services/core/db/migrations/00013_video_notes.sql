-- +goose Up
CREATE TABLE IF NOT EXISTS call_sessions (
    id                UUID PRIMARY KEY DEFAULT uuidv7(),
    appointment_id    UUID NOT NULL REFERENCES appointments(id) ON DELETE CASCADE,
    livekit_room      TEXT NOT NULL UNIQUE,
    started_at        TIMESTAMPTZ,
    ended_at          TIMESTAMPTZ,
    recording_consent JSONB NOT NULL DEFAULT '{}'::jsonb,
    recording_key     TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS clinical_notes (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    appointment_id  UUID NOT NULL REFERENCES appointments(id) ON DELETE CASCADE,
    client_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    practitioner_id UUID NOT NULL REFERENCES practitioner_profiles(user_id) ON DELETE CASCADE,
    format          TEXT NOT NULL CHECK (format IN ('soap', 'free')),
    body_enc        BYTEA NOT NULL,
    signed_at       TIMESTAMPTZ,
    amended_from    UUID REFERENCES clinical_notes(id),
    amend_reason    TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_signed_note_mutation()
RETURNS TRIGGER AS $$
BEGIN
    IF OLD.signed_at IS NOT NULL THEN
        RAISE EXCEPTION 'signed clinical_notes are immutable';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_clinical_notes_immutable
    BEFORE UPDATE OR DELETE ON clinical_notes
    FOR EACH ROW
    EXECUTE FUNCTION prevent_signed_note_mutation();

-- +goose Down
DROP TRIGGER IF EXISTS trg_clinical_notes_immutable ON clinical_notes;
DROP FUNCTION IF EXISTS prevent_signed_note_mutation();
DROP TABLE IF EXISTS clinical_notes;
DROP TABLE IF EXISTS call_sessions;
