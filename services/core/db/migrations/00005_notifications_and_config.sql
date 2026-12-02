-- +goose Up
CREATE TABLE IF NOT EXISTS notifications (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    channel      TEXT NOT NULL CHECK (channel IN ('sms', 'email', 'push')),
    template     TEXT NOT NULL,
    locale       TEXT NOT NULL DEFAULT 'en' CHECK (locale IN ('en', 'si', 'ta')),
    priority     TEXT NOT NULL DEFAULT 'normal' CHECK (priority IN ('normal', 'crisis', 'security')),
    status       TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'deferred', 'sent', 'failed')),
    scheduled_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    sent_at      TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_notifications_user ON notifications (user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS notification_preferences (
    user_id             UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    sms_enabled         BOOLEAN NOT NULL DEFAULT TRUE,
    email_enabled       BOOLEAN NOT NULL DEFAULT TRUE,
    push_enabled        BOOLEAN NOT NULL DEFAULT TRUE,
    quiet_hours_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS platform_configs (
    key        TEXT PRIMARY KEY,
    version    INT NOT NULL DEFAULT 1,
    value      JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_by UUID REFERENCES users(id),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS platform_config_history (
    id         BIGSERIAL PRIMARY KEY,
    key        TEXT NOT NULL,
    version    INT NOT NULL,
    value      JSONB NOT NULL,
    reason     TEXT NOT NULL DEFAULT '',
    updated_by UUID REFERENCES users(id),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS platform_config_history;
DROP TABLE IF EXISTS platform_configs;
DROP TABLE IF EXISTS notification_preferences;
DROP TABLE IF EXISTS notifications;
