-- name: CreateOrganization :one
INSERT INTO organizations (kind, name, billing_contact)
VALUES ($1, $2, $3)
RETURNING id, kind, name, billing_contact, created_at;

-- name: GetOrganization :one
SELECT id, kind, name, billing_contact, created_at
FROM organizations
WHERE id = $1;

-- name: CreateOrgProgram :one
INSERT INTO org_programs (org_id, credits_per_member, tier_cap, eligibility_mode, budget_cap_cents)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, org_id, credits_per_member, period_days, tier_cap, eligibility_mode, budget_cap_cents, spent_cents, starts_at, ends_at;

-- name: GetOrgProgram :one
SELECT id, org_id, credits_per_member, period_days, tier_cap, eligibility_mode, budget_cap_cents, spent_cents, starts_at, ends_at
FROM org_programs
WHERE id = $1;

-- name: CreateOrgAccessCode :one
INSERT INTO org_access_codes (code, program_id, max_uses)
VALUES ($1, $2, $3)
RETURNING code, program_id, max_uses, used_count, created_at;

-- name: GetOrgAccessCode :one
SELECT code, program_id, max_uses, used_count, created_at
FROM org_access_codes
WHERE code = $1;

-- name: IncrementOrgAccessCodeUsed :one
UPDATE org_access_codes
SET used_count = used_count + 1
WHERE code = $1 AND used_count < max_uses
RETURNING code, program_id, max_uses, used_count, created_at;

-- name: IncrementOrgProgramSpent :one
UPDATE org_programs
SET spent_cents = spent_cents + $2
WHERE id = $1 AND (budget_cap_cents = 0 OR spent_cents + $2 <= budget_cap_cents)
RETURNING id, org_id, credits_per_member, period_days, tier_cap, eligibility_mode, budget_cap_cents, spent_cents, starts_at, ends_at;

-- name: UpsertOrgEligibilityHash :exec
INSERT INTO org_eligibility_hashes (program_id, id_bidx)
VALUES ($1, $2)
ON CONFLICT (program_id, id_bidx) DO NOTHING;

-- name: UpsertOrgEnrollment :exec
INSERT INTO org_enrollments (program_id, user_id)
VALUES ($1, $2)
ON CONFLICT (program_id, user_id) DO UPDATE SET revoked_at = NULL;

-- name: CountOrgEnrolled :one
SELECT COUNT(DISTINCT e.user_id)::int AS enrolled_count
FROM org_enrollments e
JOIN org_programs p ON p.id = e.program_id
WHERE p.org_id = $1 AND e.revoked_at IS NULL;
