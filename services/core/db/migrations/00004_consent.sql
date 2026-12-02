-- +goose Up
CREATE TABLE IF NOT EXISTS consent_documents (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    kind         TEXT NOT NULL CHECK (kind IN ('terms', 'privacy', 'telehealth', 'recording', 'data_sharing', 'emergency_notice', 'practitioner_agreement')),
    version      INT NOT NULL,
    locale       TEXT NOT NULL CHECK (locale IN ('en', 'si', 'ta')),
    title        TEXT NOT NULL,
    body_md      TEXT NOT NULL,
    effective_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_by UUID REFERENCES users(id),
    UNIQUE (kind, version, locale)
);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_published_consent_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'published consent_documents are immutable: % is not permitted', TG_OP;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_consent_documents_immutable
    BEFORE UPDATE OR DELETE ON consent_documents
    FOR EACH ROW
    EXECUTE FUNCTION prevent_published_consent_mutation();

CREATE TABLE IF NOT EXISTS consent_records (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    document_id  UUID NOT NULL REFERENCES consent_documents(id),
    accepted_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    ip_hash      TEXT NOT NULL DEFAULT '',
    withdrawn_at TIMESTAMPTZ,
    UNIQUE (user_id, document_id)
);

CREATE INDEX IF NOT EXISTS idx_consent_records_user ON consent_records (user_id, withdrawn_at);

-- +goose Down
DROP TABLE IF EXISTS consent_records;
DROP TRIGGER IF EXISTS trg_consent_documents_immutable ON consent_documents;
DROP FUNCTION IF EXISTS prevent_published_consent_mutation();
DROP TABLE IF EXISTS consent_documents;
