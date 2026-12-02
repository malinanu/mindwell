-- +goose Up
CREATE TABLE IF NOT EXISTS plans (
    id          UUID PRIMARY KEY DEFAULT uuidv7(),
    kind        TEXT NOT NULL CHECK (kind IN ('single', 'package', 'subscription', 'org')),
    credits     INT NOT NULL CHECK (credits > 0),
    period_days INT NOT NULL DEFAULT 0,
    price_cents BIGINT NOT NULL CHECK (price_cents >= 0),
    currency    TEXT NOT NULL DEFAULT 'LKR',
    tier        TEXT NOT NULL CHECK (tier IN ('associate', 'senior', 'consultant')),
    active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS orders (
    id               UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan_id          UUID NOT NULL REFERENCES plans(id),
    amount_cents     BIGINT NOT NULL,
    currency         TEXT NOT NULL DEFAULT 'LKR',
    payhere_order_id TEXT NOT NULL UNIQUE,
    status           TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'failed', 'cancelled', 'refunded')),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payment_events (
    id                UUID PRIMARY KEY DEFAULT uuidv7(),
    provider_event_id TEXT NOT NULL UNIQUE,
    payload           JSONB NOT NULL,
    processed_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS subscriptions (
    id                           UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id                      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan_id                      UUID NOT NULL REFERENCES plans(id),
    payhere_recurring_token_enc  BYTEA,
    status                       TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled', 'past_due')),
    current_period_end           TIMESTAMPTZ NOT NULL,
    created_at                   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS concession_codes (
    code           TEXT PRIMARY KEY,
    discount_type  TEXT NOT NULL CHECK (discount_type IN ('percent', 'fixed_cents')),
    discount_value BIGINT NOT NULL CHECK (discount_value > 0),
    max_uses       INT NOT NULL DEFAULT 1,
    used_count     INT NOT NULL DEFAULT 0,
    expires_at     TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS concession_codes;
DROP TABLE IF EXISTS subscriptions;
DROP TABLE IF EXISTS payment_events;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS plans;
