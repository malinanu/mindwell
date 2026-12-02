-- name: ListPlatformConfigs :many
SELECT key, version, value, updated_by, updated_at
FROM platform_configs
ORDER BY key ASC;

-- name: UpsertPlatformConfig :one
INSERT INTO platform_configs (key, version, value, updated_by)
VALUES ($1, 1, $2, $3)
ON CONFLICT (key) DO UPDATE
SET version = platform_configs.version + 1,
    value = EXCLUDED.value,
    updated_by = EXCLUDED.updated_by,
    updated_at = now()
RETURNING key, version, value, updated_by, updated_at;

-- name: InsertPlatformConfigHistory :exec
INSERT INTO platform_config_history (key, version, value, reason, updated_by)
VALUES ($1, $2, $3, $4, $5);

-- name: QueryAuditLog :many
SELECT id, actor_id, actor_role, action, entity, entity_id, reason, ip_hash, prev_hash, hash, at
FROM audit_log
WHERE ($1::text = '' OR actor_id::text = $1)
  AND ($2::text = '' OR entity = $2)
  AND ($3::text = '' OR action = $3)
ORDER BY id DESC
LIMIT $4;
