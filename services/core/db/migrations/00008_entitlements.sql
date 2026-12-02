-- +goose Up
CREATE TABLE IF NOT EXISTS credit_ledger (
    id         UUID PRIMARY KEY DEFAULT uuidv7(),
    owner_kind TEXT NOT NULL CHECK (owner_kind IN ('user', 'org_program')),
    owner_id   UUID NOT NULL,
    delta      INT NOT NULL CHECK (delta <> 0),
    source     TEXT NOT NULL CHECK (source IN ('sponsored', 'employer', 'purchased')),
    max_tier   TEXT NOT NULL CHECK (max_tier IN ('associate', 'senior', 'consultant')),
    reason     TEXT NOT NULL CHECK (reason IN ('purchase', 'subscription', 'sponsorship', 'booking', 'refund', 'expiry')),
    ref_id     TEXT NOT NULL DEFAULT '',
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_credit_ledger_owner ON credit_ledger (owner_kind, owner_id, created_at ASC);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_credit_ledger_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'credit_ledger is append-only: % is not permitted', TG_OP;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_credit_ledger_immutable
    BEFORE UPDATE OR DELETE ON credit_ledger
    FOR EACH ROW
    EXECUTE FUNCTION prevent_credit_ledger_mutation();

-- +goose Down
DROP TRIGGER IF EXISTS trg_credit_ledger_immutable ON credit_ledger;
DROP FUNCTION IF EXISTS prevent_credit_ledger_mutation();
DROP TABLE IF EXISTS credit_ledger;
