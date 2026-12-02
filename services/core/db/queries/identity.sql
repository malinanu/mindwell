-- name: CreateUser :one
INSERT INTO users (email_enc, email_bidx, phone_enc, phone_bidx, password_hash, locale, dob_year)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, email_enc, email_bidx, phone_enc, phone_bidx, password_hash, locale, status, dob_year, failed_login_attempts, locked_until, created_at, updated_at;

-- name: GetUserByID :one
SELECT id, email_enc, email_bidx, phone_enc, phone_bidx, password_hash, locale, status, dob_year, failed_login_attempts, locked_until, created_at, updated_at
FROM users
WHERE id = $1;

-- name: GetUserByEmailBlindIndex :one
SELECT id, email_enc, email_bidx, phone_enc, phone_bidx, password_hash, locale, status, dob_year, failed_login_attempts, locked_until, created_at, updated_at
FROM users
WHERE email_bidx = $1;

-- name: GetUserByPhoneBlindIndex :one
SELECT id, email_enc, email_bidx, phone_enc, phone_bidx, password_hash, locale, status, dob_year, failed_login_attempts, locked_until, created_at, updated_at
FROM users
WHERE phone_bidx = $1;

-- name: UpdateUserLocale :one
UPDATE users
SET locale = $2, updated_at = now()
WHERE id = $1
RETURNING id, email_enc, email_bidx, phone_enc, phone_bidx, password_hash, locale, status, dob_year, failed_login_attempts, locked_until, created_at, updated_at;

-- name: RecordFailedLogin :exec
UPDATE users
SET failed_login_attempts = $2, locked_until = $3, updated_at = now()
WHERE id = $1;

-- name: ResetFailedLogins :exec
UPDATE users
SET failed_login_attempts = 0, locked_until = NULL, updated_at = now()
WHERE id = $1;

-- name: UpdateUserPasswordHash :exec
UPDATE users
SET password_hash = $2, failed_login_attempts = 0, locked_until = NULL, updated_at = now()
WHERE id = $1;

-- name: UpdateUserStatus :exec
UPDATE users
SET status = $2, updated_at = now()
WHERE id = $1;

-- name: AddUserRole :exec
INSERT INTO user_roles (user_id, role, scope_org_id)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, role) DO NOTHING;

-- name: ListUserRoles :many
SELECT user_id, role, scope_org_id, created_at
FROM user_roles
WHERE user_id = $1
ORDER BY created_at ASC;

-- name: CreateSession :one
INSERT INTO auth_sessions (user_id, token_hash, active_role, device, ip_hash, mfa_verified, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, user_id, token_hash, active_role, device, ip_hash, mfa_verified, expires_at, revoked_at, created_at, last_seen_at;

-- name: GetSessionByTokenHash :one
SELECT id, user_id, token_hash, active_role, device, ip_hash, mfa_verified, expires_at, revoked_at, created_at, last_seen_at
FROM auth_sessions
WHERE token_hash = $1;

-- name: ListActiveSessionsByUser :many
SELECT id, user_id, token_hash, active_role, device, ip_hash, mfa_verified, expires_at, revoked_at, created_at, last_seen_at
FROM auth_sessions
WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > now()
ORDER BY created_at DESC;

-- name: UpdateSessionActiveRole :exec
UPDATE auth_sessions
SET active_role = $2, last_seen_at = now()
WHERE id = $1 AND revoked_at IS NULL;

-- name: MarkSessionMFAVerified :exec
UPDATE auth_sessions
SET mfa_verified = TRUE, last_seen_at = now()
WHERE id = $1 AND revoked_at IS NULL;

-- name: TouchSession :exec
UPDATE auth_sessions
SET last_seen_at = now(), expires_at = $2
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeSession :exec
UPDATE auth_sessions
SET revoked_at = now()
WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL;

-- name: RevokeAllUserSessions :exec
UPDATE auth_sessions
SET revoked_at = now()
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: UpsertMFAFactor :one
INSERT INTO mfa_factors (user_id, type, secret_enc, recovery_codes_enc, verified_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, type) DO UPDATE
SET secret_enc = EXCLUDED.secret_enc,
    recovery_codes_enc = EXCLUDED.recovery_codes_enc,
    verified_at = EXCLUDED.verified_at
RETURNING id, user_id, type, secret_enc, recovery_codes_enc, verified_at, created_at;

-- name: GetMFAFactor :one
SELECT id, user_id, type, secret_enc, recovery_codes_enc, verified_at, created_at
FROM mfa_factors
WHERE user_id = $1 AND type = $2;

-- name: VerifyMFAFactor :exec
UPDATE mfa_factors
SET verified_at = now()
WHERE user_id = $1 AND type = $2;

-- name: UpdateMFARecoveryCodes :exec
UPDATE mfa_factors
SET recovery_codes_enc = $3
WHERE user_id = $1 AND type = $2;

-- name: DeleteUserMFAFactors :exec
DELETE FROM mfa_factors
WHERE user_id = $1;

-- name: CreatePasswordResetToken :one
INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING id, user_id, token_hash, expires_at, used_at, created_at;

-- name: GetPasswordResetTokenByHash :one
SELECT id, user_id, token_hash, expires_at, used_at, created_at
FROM password_reset_tokens
WHERE token_hash = $1;

-- name: MarkPasswordResetTokenUsed :exec
UPDATE password_reset_tokens
SET used_at = now()
WHERE id = $1 AND used_at IS NULL;
