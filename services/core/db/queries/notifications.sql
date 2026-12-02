-- name: CreateNotification :one
INSERT INTO notifications (user_id, channel, template, locale, priority, status, scheduled_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, user_id, channel, template, locale, priority, status, scheduled_at, sent_at, created_at;

-- name: UpdateNotificationStatus :exec
UPDATE notifications
SET status = $2, sent_at = $3
WHERE id = $1;

-- name: GetNotificationPreferences :one
SELECT user_id, sms_enabled, email_enabled, push_enabled, quiet_hours_enabled, updated_at
FROM notification_preferences
WHERE user_id = $1;

-- name: UpsertNotificationPreferences :one
INSERT INTO notification_preferences (user_id, sms_enabled, email_enabled, push_enabled, quiet_hours_enabled)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id) DO UPDATE
SET sms_enabled = EXCLUDED.sms_enabled,
    email_enabled = EXCLUDED.email_enabled,
    push_enabled = EXCLUDED.push_enabled,
    quiet_hours_enabled = EXCLUDED.quiet_hours_enabled,
    updated_at = now()
RETURNING user_id, sms_enabled, email_enabled, push_enabled, quiet_hours_enabled, updated_at;
