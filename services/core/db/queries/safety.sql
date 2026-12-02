-- name: CreateRiskFlag :one
INSERT INTO risk_flags (client_id, source, level, status, assigned_to)
VALUES ($1, $2, $3, 'open', $4)
RETURNING id, client_id, source, level, status, assigned_to, escalation_level, outcome, created_at, acknowledged_at, closed_at;

-- name: GetRiskFlag :one
SELECT id, client_id, source, level, status, assigned_to, escalation_level, outcome, created_at, acknowledged_at, closed_at
FROM risk_flags
WHERE id = $1;

-- name: ListRiskFlags :many
SELECT id, client_id, source, level, status, assigned_to, escalation_level, outcome, created_at, acknowledged_at, closed_at
FROM risk_flags
WHERE ($1::text = '' OR status = $1)
ORDER BY level DESC, created_at ASC
LIMIT 200;

-- name: AcknowledgeRiskFlag :one
UPDATE risk_flags
SET status = 'acknowledged', assigned_to = $2, acknowledged_at = now()
WHERE id = $1 AND status = 'open'
RETURNING id, client_id, source, level, status, assigned_to, escalation_level, outcome, created_at, acknowledged_at, closed_at;

-- name: EscalateRiskFlag :one
UPDATE risk_flags
SET escalation_level = escalation_level + 1
WHERE id = $1 AND status = 'open'
RETURNING id, client_id, source, level, status, assigned_to, escalation_level, outcome, created_at, acknowledged_at, closed_at;

-- name: CloseRiskFlag :one
UPDATE risk_flags
SET status = 'closed', outcome = $2, closed_at = now()
WHERE id = $1 AND status <> 'closed'
RETURNING id, client_id, source, level, status, assigned_to, escalation_level, outcome, created_at, acknowledged_at, closed_at;

-- name: CreateCrisisEvent :one
INSERT INTO crisis_events (client_id, flag_id, actions, responder_id)
VALUES ($1, $2, $3, $4)
RETURNING id, client_id, flag_id, actions, responder_id, opened_at, closed_at, outcome;

-- name: AppendCrisisAction :exec
UPDATE crisis_events
SET actions = actions || $2::jsonb, responder_id = COALESCE(responder_id, $3)
WHERE flag_id = $1;
