package identity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db/sqlcgen"
	"github.com/redis/go-redis/v9"
)

var (
	ErrNotFound = errors.New("identity record not found")
	ErrConflict = errors.New("identity record already exists")
)

// UserRecord represents a stored user row.
type UserRecord struct {
	ID                  uuid.UUID
	EmailEnc            []byte
	EmailBidx           string
	PhoneEnc            []byte
	PhoneBidx           string
	PasswordHash        string
	Locale              string
	Status              string
	DOBYear             int32
	FailedLoginAttempts int32
	LockedUntil         *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// RoleRecord represents an assigned role for a user.
type RoleRecord struct {
	UserID     uuid.UUID
	Role       authz.Role
	ScopeOrgID uuid.UUID
}

// SessionRecord represents a persisted auth session.
type SessionRecord struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	TokenHash   string
	ActiveRole  authz.Role
	Device      string
	IPHash      string
	MFAVerified bool
	ExpiresAt   time.Time
	RevokedAt   *time.Time
	CreatedAt   time.Time
	LastSeenAt  time.Time
}

// MFAFactorRecord represents an enrolled MFA factor.
type MFAFactorRecord struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	Type             string
	SecretEnc        []byte
	RecoveryCodesEnc []byte
	VerifiedAt       *time.Time
}

// ResetTokenRecord represents a single-use password reset token.
type ResetTokenRecord struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
}

// Store abstracts persistence for identity operations.
type Store interface {
	CreateUser(ctx context.Context, u UserRecord) (UserRecord, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (UserRecord, error)
	GetUserByEmailBidx(ctx context.Context, bidx string) (UserRecord, error)
	GetUserByPhoneBidx(ctx context.Context, bidx string) (UserRecord, error)
	UpdateUserLocale(ctx context.Context, id uuid.UUID, locale string) (UserRecord, error)
	RecordFailedLogin(ctx context.Context, id uuid.UUID, attempts int32, lockedUntil *time.Time) error
	ResetFailedLogins(ctx context.Context, id uuid.UUID) error
	UpdateUserPasswordHash(ctx context.Context, id uuid.UUID, hash string) error
	UpdateUserStatus(ctx context.Context, id uuid.UUID, status string) error

	AddUserRole(ctx context.Context, userID uuid.UUID, role authz.Role, scopeOrgID uuid.UUID) error
	ListUserRoles(ctx context.Context, userID uuid.UUID) ([]RoleRecord, error)

	CreateSession(ctx context.Context, s SessionRecord) (SessionRecord, error)
	GetSessionByTokenHash(ctx context.Context, tokenHash string) (SessionRecord, error)
	ListActiveSessionsByUser(ctx context.Context, userID uuid.UUID) ([]SessionRecord, error)
	UpdateSessionActiveRole(ctx context.Context, sessionID uuid.UUID, role authz.Role) error
	MarkSessionMFAVerified(ctx context.Context, sessionID uuid.UUID) error
	TouchSession(ctx context.Context, sessionID uuid.UUID, expiresAt time.Time) error
	RevokeSession(ctx context.Context, sessionID, userID uuid.UUID) error
	RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error

	UpsertMFAFactor(ctx context.Context, f MFAFactorRecord) (MFAFactorRecord, error)
	GetMFAFactor(ctx context.Context, userID uuid.UUID, factorType string) (MFAFactorRecord, error)
	VerifyMFAFactor(ctx context.Context, userID uuid.UUID, factorType string) error
	UpdateMFARecoveryCodes(ctx context.Context, userID uuid.UUID, factorType string, enc []byte) error
	DeleteUserMFAFactors(ctx context.Context, userID uuid.UUID) error

	CreatePasswordResetToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (ResetTokenRecord, error)
	GetPasswordResetTokenByHash(ctx context.Context, tokenHash string) (ResetTokenRecord, error)
	MarkPasswordResetTokenUsed(ctx context.Context, id uuid.UUID) error
}

// OTPState stores a hashed SMS OTP and attempt count in cache.
type OTPState struct {
	CodeHash  string    `json:"code_hash"`
	Purpose   string    `json:"purpose"`
	Attempts  int       `json:"attempts"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Cache abstracts Redis for session caching and OTP state.
type Cache interface {
	SetSession(ctx context.Context, tokenHash string, sess SessionRecord, ttl time.Duration) error
	GetSession(ctx context.Context, tokenHash string) (SessionRecord, bool, error)
	DeleteSession(ctx context.Context, tokenHash string) error
	SetOTP(ctx context.Context, key string, state OTPState, ttl time.Duration) error
	GetOTP(ctx context.Context, key string) (OTPState, bool, error)
	DeleteOTP(ctx context.Context, key string) error
	AllowOTPSend(ctx context.Context, phoneBidx string, limit int, window time.Duration) (bool, error)
}

// RedisCache implements Cache using Redis.
type RedisCache struct {
	client *redis.Client
}

// NewRedisCache creates a RedisCache.
func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

func (r *RedisCache) SetSession(ctx context.Context, tokenHash string, sess SessionRecord, ttl time.Duration) error {
	raw, err := json.Marshal(sess)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, "sess:"+tokenHash, raw, ttl).Err()
}

func (r *RedisCache) GetSession(ctx context.Context, tokenHash string) (SessionRecord, bool, error) {
	raw, err := r.client.Get(ctx, "sess:"+tokenHash).Bytes()
	if errors.Is(err, redis.Nil) {
		return SessionRecord{}, false, nil
	}
	if err != nil {
		return SessionRecord{}, false, err
	}
	var sess SessionRecord
	if err := json.Unmarshal(raw, &sess); err != nil {
		return SessionRecord{}, false, err
	}
	return sess, true, nil
}

func (r *RedisCache) DeleteSession(ctx context.Context, tokenHash string) error {
	return r.client.Del(ctx, "sess:"+tokenHash).Err()
}

func (r *RedisCache) SetOTP(ctx context.Context, key string, state OTPState, ttl time.Duration) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, "otp:"+key, raw, ttl).Err()
}

func (r *RedisCache) GetOTP(ctx context.Context, key string) (OTPState, bool, error) {
	raw, err := r.client.Get(ctx, "otp:"+key).Bytes()
	if errors.Is(err, redis.Nil) {
		return OTPState{}, false, nil
	}
	if err != nil {
		return OTPState{}, false, err
	}
	var st OTPState
	if err := json.Unmarshal(raw, &st); err != nil {
		return OTPState{}, false, err
	}
	return st, true, nil
}

func (r *RedisCache) DeleteOTP(ctx context.Context, key string) error {
	return r.client.Del(ctx, "otp:"+key).Err()
}

func (r *RedisCache) AllowOTPSend(ctx context.Context, phoneBidx string, limit int, window time.Duration) (bool, error) {
	k := "otp_rl:" + phoneBidx
	cnt, err := r.client.Incr(ctx, k).Result()
	if err != nil {
		return false, err
	}
	if cnt == 1 {
		_ = r.client.Expire(ctx, k, window).Err()
	}
	return int(cnt) <= limit, nil
}

// MemoryCache implements Cache in memory for unit tests.
type MemoryCache struct {
	mu       sync.Mutex
	sessions map[string]SessionRecord
	otps     map[string]OTPState
	rl       map[string]int
}

// NewMemoryCache creates an in-memory Cache.
func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		sessions: make(map[string]SessionRecord),
		otps:     make(map[string]OTPState),
		rl:       make(map[string]int),
	}
}

func (m *MemoryCache) SetSession(_ context.Context, tokenHash string, sess SessionRecord, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[tokenHash] = sess
	return nil
}

func (m *MemoryCache) GetSession(_ context.Context, tokenHash string) (SessionRecord, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[tokenHash]
	return s, ok, nil
}

func (m *MemoryCache) DeleteSession(_ context.Context, tokenHash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, tokenHash)
	return nil
}

func (m *MemoryCache) SetOTP(_ context.Context, key string, state OTPState, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.otps[key] = state
	return nil
}

func (m *MemoryCache) GetOTP(_ context.Context, key string) (OTPState, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.otps[key]
	return st, ok, nil
}

func (m *MemoryCache) DeleteOTP(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.otps, key)
	return nil
}

func (m *MemoryCache) AllowOTPSend(_ context.Context, phoneBidx string, limit int, _ time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rl[phoneBidx]++
	return m.rl[phoneBidx] <= limit, nil
}

// PGStore implements Store using sqlcgen.Querier.
type PGStore struct {
	q sqlcgen.Querier
}

// NewPGStore creates a PostgreSQL-backed Store.
func NewPGStore(q sqlcgen.Querier) *PGStore {
	return &PGStore{q: q}
}

func (s *PGStore) CreateUser(ctx context.Context, u UserRecord) (UserRecord, error) {
	row, err := s.q.CreateUser(ctx, sqlcgen.CreateUserParams{
		EmailEnc:     u.EmailEnc,
		EmailBidx:    toPgText(u.EmailBidx),
		PhoneEnc:     u.PhoneEnc,
		PhoneBidx:    toPgText(u.PhoneBidx),
		PasswordHash: u.PasswordHash,
		Locale:       u.Locale,
		DobYear:      u.DOBYear,
	})
	if err != nil {
		return UserRecord{}, err
	}
	return mapUser(row), nil
}

func (s *PGStore) GetUserByID(ctx context.Context, id uuid.UUID) (UserRecord, error) {
	row, err := s.q.GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return UserRecord{}, ErrNotFound
	}
	if err != nil {
		return UserRecord{}, err
	}
	return mapUser(row), nil
}

func (s *PGStore) GetUserByEmailBidx(ctx context.Context, bidx string) (UserRecord, error) {
	row, err := s.q.GetUserByEmailBlindIndex(ctx, toPgText(bidx))
	if errors.Is(err, pgx.ErrNoRows) {
		return UserRecord{}, ErrNotFound
	}
	if err != nil {
		return UserRecord{}, err
	}
	return mapUser(row), nil
}

func (s *PGStore) GetUserByPhoneBidx(ctx context.Context, bidx string) (UserRecord, error) {
	row, err := s.q.GetUserByPhoneBlindIndex(ctx, toPgText(bidx))
	if errors.Is(err, pgx.ErrNoRows) {
		return UserRecord{}, ErrNotFound
	}
	if err != nil {
		return UserRecord{}, err
	}
	return mapUser(row), nil
}

func (s *PGStore) UpdateUserLocale(ctx context.Context, id uuid.UUID, locale string) (UserRecord, error) {
	row, err := s.q.UpdateUserLocale(ctx, sqlcgen.UpdateUserLocaleParams{ID: id, Locale: locale})
	if err != nil {
		return UserRecord{}, err
	}
	return mapUser(row), nil
}

func (s *PGStore) RecordFailedLogin(ctx context.Context, id uuid.UUID, attempts int32, lockedUntil *time.Time) error {
	return s.q.RecordFailedLogin(ctx, sqlcgen.RecordFailedLoginParams{
		ID:                  id,
		FailedLoginAttempts: attempts,
		LockedUntil:         toPgTimestamptz(lockedUntil),
	})
}

func (s *PGStore) ResetFailedLogins(ctx context.Context, id uuid.UUID) error {
	return s.q.ResetFailedLogins(ctx, id)
}

func (s *PGStore) UpdateUserPasswordHash(ctx context.Context, id uuid.UUID, hash string) error {
	return s.q.UpdateUserPasswordHash(ctx, sqlcgen.UpdateUserPasswordHashParams{ID: id, PasswordHash: hash})
}

func (s *PGStore) UpdateUserStatus(ctx context.Context, id uuid.UUID, status string) error {
	return s.q.UpdateUserStatus(ctx, sqlcgen.UpdateUserStatusParams{ID: id, Status: status})
}

func (s *PGStore) AddUserRole(ctx context.Context, userID uuid.UUID, role authz.Role, scopeOrgID uuid.UUID) error {
	return s.q.AddUserRole(ctx, sqlcgen.AddUserRoleParams{
		UserID:     userID,
		Role:       string(role),
		ScopeOrgID: toPgUUID(scopeOrgID),
	})
}

func (s *PGStore) ListUserRoles(ctx context.Context, userID uuid.UUID) ([]RoleRecord, error) {
	rows, err := s.q.ListUserRoles(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]RoleRecord, 0, len(rows))
	for _, r := range rows {
		var scope uuid.UUID
		if r.ScopeOrgID.Valid {
			scope = uuid.UUID(r.ScopeOrgID.Bytes)
		}
		out = append(out, RoleRecord{UserID: r.UserID, Role: authz.Role(r.Role), ScopeOrgID: scope})
	}
	return out, nil
}

func (s *PGStore) CreateSession(ctx context.Context, sess SessionRecord) (SessionRecord, error) {
	row, err := s.q.CreateSession(ctx, sqlcgen.CreateSessionParams{
		UserID:      sess.UserID,
		TokenHash:   sess.TokenHash,
		ActiveRole:  string(sess.ActiveRole),
		Device:      sess.Device,
		IpHash:      sess.IPHash,
		MfaVerified: sess.MFAVerified,
		ExpiresAt:   sess.ExpiresAt,
	})
	if err != nil {
		return SessionRecord{}, err
	}
	return mapSession(row), nil
}

func (s *PGStore) GetSessionByTokenHash(ctx context.Context, tokenHash string) (SessionRecord, error) {
	row, err := s.q.GetSessionByTokenHash(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return SessionRecord{}, ErrNotFound
	}
	if err != nil {
		return SessionRecord{}, err
	}
	return mapSession(row), nil
}

func (s *PGStore) ListActiveSessionsByUser(ctx context.Context, userID uuid.UUID) ([]SessionRecord, error) {
	rows, err := s.q.ListActiveSessionsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]SessionRecord, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapSession(r))
	}
	return out, nil
}

func (s *PGStore) UpdateSessionActiveRole(ctx context.Context, sessionID uuid.UUID, role authz.Role) error {
	return s.q.UpdateSessionActiveRole(ctx, sqlcgen.UpdateSessionActiveRoleParams{ID: sessionID, ActiveRole: string(role)})
}

func (s *PGStore) MarkSessionMFAVerified(ctx context.Context, sessionID uuid.UUID) error {
	return s.q.MarkSessionMFAVerified(ctx, sessionID)
}

func (s *PGStore) TouchSession(ctx context.Context, sessionID uuid.UUID, expiresAt time.Time) error {
	return s.q.TouchSession(ctx, sqlcgen.TouchSessionParams{ID: sessionID, ExpiresAt: expiresAt})
}

func (s *PGStore) RevokeSession(ctx context.Context, sessionID, userID uuid.UUID) error {
	return s.q.RevokeSession(ctx, sqlcgen.RevokeSessionParams{ID: sessionID, UserID: userID})
}

func (s *PGStore) RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	return s.q.RevokeAllUserSessions(ctx, userID)
}

func (s *PGStore) UpsertMFAFactor(ctx context.Context, f MFAFactorRecord) (MFAFactorRecord, error) {
	row, err := s.q.UpsertMFAFactor(ctx, sqlcgen.UpsertMFAFactorParams{
		UserID:           f.UserID,
		Type:             f.Type,
		SecretEnc:        f.SecretEnc,
		RecoveryCodesEnc: f.RecoveryCodesEnc,
		VerifiedAt:       toPgTimestamptz(f.VerifiedAt),
	})
	if err != nil {
		return MFAFactorRecord{}, err
	}
	return MFAFactorRecord{
		ID:               row.ID,
		UserID:           row.UserID,
		Type:             row.Type,
		SecretEnc:        row.SecretEnc,
		RecoveryCodesEnc: row.RecoveryCodesEnc,
		VerifiedAt:       fromPgTimestamptz(row.VerifiedAt),
	}, nil
}

func (s *PGStore) GetMFAFactor(ctx context.Context, userID uuid.UUID, factorType string) (MFAFactorRecord, error) {
	row, err := s.q.GetMFAFactor(ctx, sqlcgen.GetMFAFactorParams{UserID: userID, Type: factorType})
	if errors.Is(err, pgx.ErrNoRows) {
		return MFAFactorRecord{}, ErrNotFound
	}
	if err != nil {
		return MFAFactorRecord{}, err
	}
	return MFAFactorRecord{
		ID:               row.ID,
		UserID:           row.UserID,
		Type:             row.Type,
		SecretEnc:        row.SecretEnc,
		RecoveryCodesEnc: row.RecoveryCodesEnc,
		VerifiedAt:       fromPgTimestamptz(row.VerifiedAt),
	}, nil
}

func (s *PGStore) VerifyMFAFactor(ctx context.Context, userID uuid.UUID, factorType string) error {
	return s.q.VerifyMFAFactor(ctx, sqlcgen.VerifyMFAFactorParams{UserID: userID, Type: factorType})
}

func (s *PGStore) UpdateMFARecoveryCodes(ctx context.Context, userID uuid.UUID, factorType string, enc []byte) error {
	return s.q.UpdateMFARecoveryCodes(ctx, sqlcgen.UpdateMFARecoveryCodesParams{UserID: userID, Type: factorType, RecoveryCodesEnc: enc})
}

func (s *PGStore) DeleteUserMFAFactors(ctx context.Context, userID uuid.UUID) error {
	return s.q.DeleteUserMFAFactors(ctx, userID)
}

func (s *PGStore) CreatePasswordResetToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (ResetTokenRecord, error) {
	row, err := s.q.CreatePasswordResetToken(ctx, sqlcgen.CreatePasswordResetTokenParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return ResetTokenRecord{}, err
	}
	return ResetTokenRecord{
		ID:        row.ID,
		UserID:    row.UserID,
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt,
		UsedAt:    fromPgTimestamptz(row.UsedAt),
	}, nil
}

func (s *PGStore) GetPasswordResetTokenByHash(ctx context.Context, tokenHash string) (ResetTokenRecord, error) {
	row, err := s.q.GetPasswordResetTokenByHash(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return ResetTokenRecord{}, ErrNotFound
	}
	if err != nil {
		return ResetTokenRecord{}, err
	}
	return ResetTokenRecord{
		ID:        row.ID,
		UserID:    row.UserID,
		TokenHash: row.TokenHash,
		ExpiresAt: row.ExpiresAt,
		UsedAt:    fromPgTimestamptz(row.UsedAt),
	}, nil
}

func (s *PGStore) MarkPasswordResetTokenUsed(ctx context.Context, id uuid.UUID) error {
	return s.q.MarkPasswordResetTokenUsed(ctx, id)
}

func toPgText(v string) pgtype.Text {
	if v == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: v, Valid: true}
}

func toPgTimestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func fromPgTimestamptz(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func toPgUUID(id uuid.UUID) pgtype.UUID {
	if id == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: id, Valid: true}
}

func mapUser(u sqlcgen.User) UserRecord {
	return UserRecord{
		ID:                  u.ID,
		EmailEnc:            u.EmailEnc,
		EmailBidx:           u.EmailBidx.String,
		PhoneEnc:            u.PhoneEnc,
		PhoneBidx:           u.PhoneBidx.String,
		PasswordHash:        u.PasswordHash,
		Locale:              u.Locale,
		Status:              u.Status,
		DOBYear:             u.DobYear,
		FailedLoginAttempts: u.FailedLoginAttempts,
		LockedUntil:         fromPgTimestamptz(u.LockedUntil),
		CreatedAt:           u.CreatedAt,
		UpdatedAt:           u.UpdatedAt,
	}
}

func mapSession(s sqlcgen.AuthSession) SessionRecord {
	return SessionRecord{
		ID:          s.ID,
		UserID:      s.UserID,
		TokenHash:   s.TokenHash,
		ActiveRole:  authz.Role(s.ActiveRole),
		Device:      s.Device,
		IPHash:      s.IpHash,
		MFAVerified: s.MfaVerified,
		ExpiresAt:   s.ExpiresAt,
		RevokedAt:   fromPgTimestamptz(s.RevokedAt),
		CreatedAt:   s.CreatedAt,
		LastSeenAt:  s.LastSeenAt,
	}
}

// MemoryStore implements Store in memory for unit tests.
type MemoryStore struct {
	mu          sync.Mutex
	users       map[uuid.UUID]UserRecord
	emailIdx    map[string]uuid.UUID
	phoneIdx    map[string]uuid.UUID
	roles       map[uuid.UUID][]RoleRecord
	sessions    map[uuid.UUID]SessionRecord
	sessByToken map[string]uuid.UUID
	mfa         map[string]MFAFactorRecord
	resets      map[string]ResetTokenRecord
}

// NewMemoryStore creates an in-memory identity Store for testing.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:       make(map[uuid.UUID]UserRecord),
		emailIdx:    make(map[string]uuid.UUID),
		phoneIdx:    make(map[string]uuid.UUID),
		roles:       make(map[uuid.UUID][]RoleRecord),
		sessions:    make(map[uuid.UUID]SessionRecord),
		sessByToken: make(map[string]uuid.UUID),
		mfa:         make(map[string]MFAFactorRecord),
		resets:      make(map[string]ResetTokenRecord),
	}
}

func (m *MemoryStore) CreateUser(_ context.Context, u UserRecord) (UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u.EmailBidx != "" {
		if _, exists := m.emailIdx[u.EmailBidx]; exists {
			return UserRecord{}, ErrConflict
		}
	}
	if u.PhoneBidx != "" {
		if _, exists := m.phoneIdx[u.PhoneBidx]; exists {
			return UserRecord{}, ErrConflict
		}
	}
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	if u.Status == "" {
		u.Status = "active"
	}
	now := time.Now().UTC()
	u.CreatedAt = now
	u.UpdatedAt = now
	m.users[u.ID] = u
	if u.EmailBidx != "" {
		m.emailIdx[u.EmailBidx] = u.ID
	}
	if u.PhoneBidx != "" {
		m.phoneIdx[u.PhoneBidx] = u.ID
	}
	return u, nil
}

func (m *MemoryStore) GetUserByID(_ context.Context, id uuid.UUID) (UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return UserRecord{}, ErrNotFound
	}
	return u, nil
}

func (m *MemoryStore) GetUserByEmailBidx(_ context.Context, bidx string) (UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.emailIdx[bidx]
	if !ok {
		return UserRecord{}, ErrNotFound
	}
	return m.users[id], nil
}

func (m *MemoryStore) GetUserByPhoneBidx(_ context.Context, bidx string) (UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.phoneIdx[bidx]
	if !ok {
		return UserRecord{}, ErrNotFound
	}
	return m.users[id], nil
}

func (m *MemoryStore) UpdateUserLocale(_ context.Context, id uuid.UUID, locale string) (UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return UserRecord{}, ErrNotFound
	}
	u.Locale = locale
	u.UpdatedAt = time.Now().UTC()
	m.users[id] = u
	return u, nil
}

func (m *MemoryStore) RecordFailedLogin(_ context.Context, id uuid.UUID, attempts int32, lockedUntil *time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	u.FailedLoginAttempts = attempts
	u.LockedUntil = lockedUntil
	m.users[id] = u
	return nil
}

func (m *MemoryStore) ResetFailedLogins(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	u.FailedLoginAttempts = 0
	u.LockedUntil = nil
	m.users[id] = u
	return nil
}

func (m *MemoryStore) UpdateUserPasswordHash(_ context.Context, id uuid.UUID, hash string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	u.PasswordHash = hash
	u.FailedLoginAttempts = 0
	u.LockedUntil = nil
	m.users[id] = u
	return nil
}

func (m *MemoryStore) UpdateUserStatus(_ context.Context, id uuid.UUID, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return ErrNotFound
	}
	u.Status = status
	m.users[id] = u
	return nil
}

func (m *MemoryStore) AddUserRole(_ context.Context, userID uuid.UUID, role authz.Role, scopeOrgID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.roles[userID] {
		if r.Role == role {
			return nil
		}
	}
	m.roles[userID] = append(m.roles[userID], RoleRecord{UserID: userID, Role: role, ScopeOrgID: scopeOrgID})
	return nil
}

func (m *MemoryStore) ListUserRoles(_ context.Context, userID uuid.UUID) ([]RoleRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]RoleRecord, len(m.roles[userID]))
	copy(out, m.roles[userID])
	return out, nil
}

func (m *MemoryStore) CreateSession(_ context.Context, s SessionRecord) (SessionRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	now := time.Now().UTC()
	s.CreatedAt = now
	s.LastSeenAt = now
	m.sessions[s.ID] = s
	m.sessByToken[s.TokenHash] = s.ID
	return s, nil
}

func (m *MemoryStore) GetSessionByTokenHash(_ context.Context, tokenHash string) (SessionRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.sessByToken[tokenHash]
	if !ok {
		return SessionRecord{}, ErrNotFound
	}
	return m.sessions[id], nil
}

func (m *MemoryStore) ListActiveSessionsByUser(_ context.Context, userID uuid.UUID) ([]SessionRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	var out []SessionRecord
	for _, s := range m.sessions {
		if s.UserID == userID && s.RevokedAt == nil && s.ExpiresAt.After(now) {
			out = append(out, s)
		}
	}
	return out, nil
}

func (m *MemoryStore) UpdateSessionActiveRole(_ context.Context, sessionID uuid.UUID, role authz.Role) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[sessionID]
	if !ok || s.RevokedAt != nil {
		return ErrNotFound
	}
	s.ActiveRole = role
	s.LastSeenAt = time.Now().UTC()
	m.sessions[sessionID] = s
	return nil
}

func (m *MemoryStore) MarkSessionMFAVerified(_ context.Context, sessionID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[sessionID]
	if !ok || s.RevokedAt != nil {
		return ErrNotFound
	}
	s.MFAVerified = true
	s.LastSeenAt = time.Now().UTC()
	m.sessions[sessionID] = s
	return nil
}

func (m *MemoryStore) TouchSession(_ context.Context, sessionID uuid.UUID, expiresAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[sessionID]
	if !ok || s.RevokedAt != nil {
		return ErrNotFound
	}
	s.LastSeenAt = time.Now().UTC()
	s.ExpiresAt = expiresAt
	m.sessions[sessionID] = s
	return nil
}

func (m *MemoryStore) RevokeSession(_ context.Context, sessionID, userID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[sessionID]
	if !ok || s.UserID != userID {
		return ErrNotFound
	}
	now := time.Now().UTC()
	s.RevokedAt = &now
	m.sessions[sessionID] = s
	return nil
}

func (m *MemoryStore) RevokeAllUserSessions(_ context.Context, userID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	for id, s := range m.sessions {
		if s.UserID == userID && s.RevokedAt == nil {
			s.RevokedAt = &now
			m.sessions[id] = s
		}
	}
	return nil
}

func (m *MemoryStore) UpsertMFAFactor(_ context.Context, f MFAFactorRecord) (MFAFactorRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if f.ID == uuid.Nil {
		f.ID = uuid.New()
	}
	m.mfa[fmt.Sprintf("%s:%s", f.UserID, f.Type)] = f
	return f, nil
}

func (m *MemoryStore) GetMFAFactor(_ context.Context, userID uuid.UUID, factorType string) (MFAFactorRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.mfa[fmt.Sprintf("%s:%s", userID, factorType)]
	if !ok {
		return MFAFactorRecord{}, ErrNotFound
	}
	return f, nil
}

func (m *MemoryStore) VerifyMFAFactor(_ context.Context, userID uuid.UUID, factorType string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := fmt.Sprintf("%s:%s", userID, factorType)
	f, ok := m.mfa[k]
	if !ok {
		return ErrNotFound
	}
	now := time.Now().UTC()
	f.VerifiedAt = &now
	m.mfa[k] = f
	return nil
}

func (m *MemoryStore) UpdateMFARecoveryCodes(_ context.Context, userID uuid.UUID, factorType string, enc []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := fmt.Sprintf("%s:%s", userID, factorType)
	f, ok := m.mfa[k]
	if !ok {
		return ErrNotFound
	}
	f.RecoveryCodesEnc = enc
	m.mfa[k] = f
	return nil
}

func (m *MemoryStore) DeleteUserMFAFactors(_ context.Context, userID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.mfa, fmt.Sprintf("%s:totp", userID))
	delete(m.mfa, fmt.Sprintf("%s:sms", userID))
	return nil
}

func (m *MemoryStore) CreatePasswordResetToken(_ context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (ResetTokenRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec := ResetTokenRecord{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}
	m.resets[tokenHash] = rec
	return rec, nil
}

func (m *MemoryStore) GetPasswordResetTokenByHash(_ context.Context, tokenHash string) (ResetTokenRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.resets[tokenHash]
	if !ok {
		return ResetTokenRecord{}, ErrNotFound
	}
	return rec, nil
}

func (m *MemoryStore) MarkPasswordResetTokenUsed(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	for k, r := range m.resets {
		if r.ID == id {
			r.UsedAt = &now
			m.resets[k] = r
			return nil
		}
	}
	return ErrNotFound
}
