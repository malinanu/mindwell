-- name: UpsertPractitionerProfile :one
INSERT INTO practitioner_profiles (user_id, display_name, category, is_clinical, tier, bio_by_locale, years_experience, capacity, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (user_id) DO UPDATE
SET display_name = EXCLUDED.display_name,
    category = EXCLUDED.category,
    is_clinical = EXCLUDED.is_clinical,
    tier = EXCLUDED.tier,
    bio_by_locale = EXCLUDED.bio_by_locale,
    years_experience = EXCLUDED.years_experience,
    capacity = EXCLUDED.capacity,
    status = EXCLUDED.status,
    updated_at = now()
RETURNING user_id, display_name, category, is_clinical, tier, bio_by_locale, years_experience, capacity, status, reject_reason, created_at, updated_at;

-- name: GetPractitionerProfile :one
SELECT user_id, display_name, category, is_clinical, tier, bio_by_locale, years_experience, capacity, status, reject_reason, created_at, updated_at
FROM practitioner_profiles
WHERE user_id = $1;

-- name: ListPractitionersByStatus :many
SELECT user_id, display_name, category, is_clinical, tier, bio_by_locale, years_experience, capacity, status, reject_reason, created_at, updated_at
FROM practitioner_profiles
WHERE ($1::text = '' OR status = $1)
ORDER BY updated_at DESC
LIMIT 200;

-- name: SearchActivePractitioners :many
SELECT user_id, display_name, category, is_clinical, tier, bio_by_locale, years_experience, capacity, status, reject_reason, created_at, updated_at
FROM practitioner_profiles
WHERE status = 'active'
  AND ($1::text = '' OR display_name % $1 OR display_name ILIKE '%' || $1 || '%')
  AND ($2::text = '' OR tier = $2)
ORDER BY display_name ASC
LIMIT 100;

-- name: ApprovePractitioner :one
UPDATE practitioner_profiles
SET status = 'active', tier = $2, reject_reason = NULL, updated_at = now()
WHERE user_id = $1
RETURNING user_id, display_name, category, is_clinical, tier, bio_by_locale, years_experience, capacity, status, reject_reason, created_at, updated_at;

-- name: RejectPractitioner :one
UPDATE practitioner_profiles
SET status = 'rejected', reject_reason = $2, updated_at = now()
WHERE user_id = $1
RETURNING user_id, display_name, category, is_clinical, tier, bio_by_locale, years_experience, capacity, status, reject_reason, created_at, updated_at;

-- name: InsertPractitionerCredential :one
INSERT INTO practitioner_credentials (practitioner_id, type, issuer, number_enc, file_key)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, practitioner_id, type, issuer, number_enc, file_key, expires_at, verified_by, verified_at, created_at;

-- name: InsertPractitionerReview :one
INSERT INTO practitioner_reviews (practitioner_id, kind, score, notes, reviewer_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, practitioner_id, kind, score, notes, reviewer_id, created_at;
