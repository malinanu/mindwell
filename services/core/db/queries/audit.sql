-- name: GetLatestAuditHash :one
SELECT id, hash
FROM audit_log
ORDER BY id DESC
LIMIT 1;

-- name: InsertAuditLog :one
INSERT INTO audit_log (
    actor_id, actor_role, action, entity, entity_id, reason, ip_hash, prev_hash, hash, at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING id, actor_id, actor_role, action, entity, entity_id, reason, ip_hash, prev_hash, hash, at;

-- name: ListAuditLogAsc :many
SELECT id, actor_id, actor_role, action, entity, entity_id, reason, ip_hash, prev_hash, hash, at
FROM audit_log
ORDER BY id ASC
LIMIT $1 OFFSET $2;
