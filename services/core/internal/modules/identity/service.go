package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/mailer"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/sms"
)

const (
	piiRecordClass      = "pii"
	clientSessionTTL    = 7 * 24 * time.Hour
	staffSessionTTL     = 30 * time.Minute
	otpTTL              = 5 * time.Minute
	otpMaxAttempts      = 5
	otpSendLimit        = 3
	otpSendWindow       = 10 * time.Minute
	resetTokenTTL       = 30 * time.Minute
	maxFailedLogins     = 10
	lockoutDuration     = 15 * time.Minute
	minAdultAge         = 18
)

var (
	ErrUnderAge           = errors.New("mindwell is available to adults aged 18 and over; please contact 1926 or a trusted adult for youth support")
	ErrInvalidInput       = errors.New("invalid input")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountLocked      = errors.New("account temporarily locked")
	ErrAccountSuspended   = errors.New("account is suspended")
	ErrOTPRateLimited     = errors.New("too many otp requests")
	ErrInvalidOTP         = errors.New("invalid or expired otp")
	ErrInvalidResetToken  = errors.New("invalid or expired reset token")
	ErrMFARequired        = errors.New("mfa verification required")
	ErrRoleNotAssigned    = errors.New("role not assigned to user")
)

// Profile is the safe, non-PHI user representation returned by auth endpoints.
type Profile struct {
	ID         uuid.UUID
	Locale     string
	Status     string
	ActiveRole authz.Role
	Roles      []authz.Role
	MFAEnabled bool
}

// AuthResult holds the session token and user profile after login/signup/MFA.
type AuthResult struct {
	Token       string
	MFARequired bool
	User        Profile
}

// TOTPEnrollment holds the TOTP setup details shown once to the user.
type TOTPEnrollment struct {
	Secret        string
	OTPAuthURI    string
	RecoveryCodes []string
}

// Service implements all identity, session, OTP, TOTP, and password-reset use cases.
type Service struct {
	store         Store
	cache         Cache
	cipher        *crypto.EnvelopeCipher
	blindIndexKey []byte
	audit         *audit.Writer
	sms           sms.Sender
	mailer        mailer.Mailer
	breach        BreachChecker
	appURL        string
	nowFunc       func() time.Time
}

// NewService constructs an identity Service.
func NewService(
	store Store,
	cache Cache,
	cipher *crypto.EnvelopeCipher,
	blindIndexKey []byte,
	auditWriter *audit.Writer,
	smsSender sms.Sender,
	mailSender mailer.Mailer,
	breachChecker BreachChecker,
	appURL string,
) *Service {
	if breachChecker == nil {
		breachChecker = &FakeBreachChecker{}
	}
	if appURL == "" {
		appURL = "http://localhost:3000"
	}
	return &Service{
		store:         store,
		cache:         cache,
		cipher:        cipher,
		blindIndexKey: blindIndexKey,
		audit:         auditWriter,
		sms:           smsSender,
		mailer:        mailSender,
		breach:        breachChecker,
		appURL:        strings.TrimRight(appURL, "/"),
		nowFunc:       func() time.Time { return time.Now().UTC() },
	}
}

// SignupInput carries fields for new adult client registration.
type SignupInput struct {
	Email    string
	Phone    string
	Password string
	DOBYear  int
	Locale   string
	Device   string
	IPHash   string
}

// Signup registers a new 18+ client account with encrypted email/phone and blind indexes.
func (s *Service) Signup(ctx context.Context, in SignupInput) (AuthResult, error) {
	now := s.nowFunc()
	if in.DOBYear <= 1900 || now.Year()-in.DOBYear < minAdultAge {
		return AuthResult{}, ErrUnderAge
	}
	locale := normalizeLocale(in.Locale)
	email := normalizeEmail(in.Email)
	phone := normalizePhone(in.Phone)
	if email == "" && phone == "" {
		return AuthResult{}, fmt.Errorf("%w: email or phone is required", ErrInvalidInput)
	}
	if email != "" {
		if _, err := mail.ParseAddress(email); err != nil {
			return AuthResult{}, fmt.Errorf("%w: invalid email", ErrInvalidInput)
		}
	}
	if len(in.Password) < MinPasswordLength {
		return AuthResult{}, ErrPasswordTooShort
	}
	if breached, err := s.breach.IsBreached(ctx, in.Password); err == nil && breached {
		return AuthResult{}, ErrPasswordBreached
	}

	pwHash, err := HashPassword(in.Password)
	if err != nil {
		return AuthResult{}, err
	}

	var emailEnc, phoneEnc []byte
	var emailBidx, phoneBidx string
	if email != "" {
		emailBidx, err = crypto.BlindIndex(s.blindIndexKey, email)
		if err != nil {
			return AuthResult{}, err
		}
		if _, err := s.store.GetUserByEmailBidx(ctx, emailBidx); err == nil {
			return AuthResult{}, ErrConflict
		}
		emailEnc, err = s.cipher.Encrypt(ctx, piiRecordClass, []byte(email))
		if err != nil {
			return AuthResult{}, err
		}
	}
	if phone != "" {
		phoneBidx, err = crypto.BlindIndex(s.blindIndexKey, phone)
		if err != nil {
			return AuthResult{}, err
		}
		if _, err := s.store.GetUserByPhoneBidx(ctx, phoneBidx); err == nil {
			return AuthResult{}, ErrConflict
		}
		phoneEnc, err = s.cipher.Encrypt(ctx, piiRecordClass, []byte(phone))
		if err != nil {
			return AuthResult{}, err
		}
	}

	user, err := s.store.CreateUser(ctx, UserRecord{
		EmailEnc:     emailEnc,
		EmailBidx:    emailBidx,
		PhoneEnc:     phoneEnc,
		PhoneBidx:    phoneBidx,
		PasswordHash: pwHash,
		Locale:       locale,
		Status:       "active",
		DOBYear:      int32(in.DOBYear), //nolint:gosec // validated >= 1901 and <= currentYear-18
	})
	if err != nil {
		return AuthResult{}, err
	}
	if err := s.store.AddUserRole(ctx, user.ID, authz.RoleClient, uuid.Nil); err != nil {
		return AuthResult{}, err
	}

	rawToken, _, err := s.createSession(ctx, user.ID, authz.RoleClient, in.Device, in.IPHash, false)
	if err != nil {
		return AuthResult{}, err
	}
	s.recordAudit(ctx, user.ID, authz.RoleClient, "auth.signup", "user", user.ID.String(), "", in.IPHash)

	return AuthResult{
		Token:       rawToken,
		MFARequired: false,
		User: Profile{
			ID:         user.ID,
			Locale:     user.Locale,
			Status:     user.Status,
			ActiveRole: authz.RoleClient,
			Roles:      []authz.Role{authz.RoleClient},
			MFAEnabled: false,
		},
	}, nil
}

// Login authenticates a user by email or phone and password with brute-force lockout.
func (s *Service) Login(ctx context.Context, identifier, password, device, ipHash string) (AuthResult, error) {
	user, err := s.findUserByIdentifier(ctx, identifier)
	if err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	if user.Status == "suspended" || user.Status == "deleted" {
		return AuthResult{}, ErrAccountSuspended
	}
	now := s.nowFunc()
	if user.LockedUntil != nil && user.LockedUntil.After(now) {
		return AuthResult{}, ErrAccountLocked
	}
	if !VerifyPassword(password, user.PasswordHash) {
		attempts := user.FailedLoginAttempts + 1
		var lockUntil *time.Time
		if attempts >= maxFailedLogins {
			t := now.Add(lockoutDuration)
			lockUntil = &t
		}
		_ = s.store.RecordFailedLogin(ctx, user.ID, attempts, lockUntil)
		if lockUntil != nil {
			s.recordAudit(ctx, user.ID, authz.RoleClient, "auth.lockout", "user", user.ID.String(), "max_failed_logins", ipHash)
			return AuthResult{}, ErrAccountLocked
		}
		return AuthResult{}, ErrInvalidCredentials
	}
	if user.FailedLoginAttempts > 0 || user.LockedUntil != nil {
		_ = s.store.ResetFailedLogins(ctx, user.ID)
	}

	roles, err := s.store.ListUserRoles(ctx, user.ID)
	if err != nil {
		return AuthResult{}, err
	}
	activeRole := defaultActiveRole(roles)
	mfaEnabled := s.isTOTPEnabled(ctx, user.ID)
	mfaRequired := activeRole.RequiresMFA() || mfaEnabled

	rawToken, _, err := s.createSession(ctx, user.ID, activeRole, device, ipHash, false)
	if err != nil {
		return AuthResult{}, err
	}
	s.recordAudit(ctx, user.ID, activeRole, "auth.login", "user", user.ID.String(), "", ipHash)

	return AuthResult{
		Token:       rawToken,
		MFARequired: mfaRequired,
		User: Profile{
			ID:         user.ID,
			Locale:     user.Locale,
			Status:     user.Status,
			ActiveRole: activeRole,
			Roles:      extractRoleNames(roles),
			MFAEnabled: mfaEnabled,
		},
	}, nil
}

// SendOTP generates a 6-digit OTP, stores its SHA-256 hash in cache, and dispatches via SMS.
func (s *Service) SendOTP(ctx context.Context, phone, purpose string) error {
	norm := normalizePhone(phone)
	if norm == "" {
		return fmt.Errorf("%w: invalid phone number", ErrInvalidInput)
	}
	bidx, err := crypto.BlindIndex(s.blindIndexKey, norm)
	if err != nil {
		return err
	}
	allowed, err := s.cache.AllowOTPSend(ctx, bidx, otpSendLimit, otpSendWindow)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrOTPRateLimited
	}
	code, err := generateNumericCode(6)
	if err != nil {
		return err
	}
	state := OTPState{
		CodeHash:  hashToken(code),
		Purpose:   purpose,
		Attempts:  0,
		ExpiresAt: s.nowFunc().Add(otpTTL),
	}
	if err := s.cache.SetOTP(ctx, otpCacheKey(bidx, purpose), state, otpTTL); err != nil {
		return err
	}
	if s.sms != nil {
		msg := fmt.Sprintf("Your MindWell verification code is %s. It expires in 5 minutes.", code)
		if err := s.sms.Send(ctx, norm, msg); err != nil {
			return fmt.Errorf("send otp sms: %w", err)
		}
	}
	return nil
}

// VerifyOTP validates an OTP code (5-minute TTL, max 5 attempts) and logs the user in for login purpose.
func (s *Service) VerifyOTP(ctx context.Context, phone, code, purpose, device, ipHash string) (AuthResult, error) {
	norm := normalizePhone(phone)
	if norm == "" {
		return AuthResult{}, ErrInvalidOTP
	}
	bidx, err := crypto.BlindIndex(s.blindIndexKey, norm)
	if err != nil {
		return AuthResult{}, err
	}
	key := otpCacheKey(bidx, purpose)
	state, ok, err := s.cache.GetOTP(ctx, key)
	if err != nil || !ok {
		return AuthResult{}, ErrInvalidOTP
	}
	if s.nowFunc().After(state.ExpiresAt) || state.Attempts >= otpMaxAttempts {
		_ = s.cache.DeleteOTP(ctx, key)
		return AuthResult{}, ErrInvalidOTP
	}
	if hashToken(strings.TrimSpace(code)) != state.CodeHash {
		state.Attempts++
		if state.Attempts >= otpMaxAttempts {
			_ = s.cache.DeleteOTP(ctx, key)
		} else {
			_ = s.cache.SetOTP(ctx, key, state, time.Until(state.ExpiresAt))
		}
		return AuthResult{}, ErrInvalidOTP
	}
	_ = s.cache.DeleteOTP(ctx, key)

	user, err := s.store.GetUserByPhoneBidx(ctx, bidx)
	if err != nil {
		return AuthResult{}, ErrInvalidOTP
	}
	roles, err := s.store.ListUserRoles(ctx, user.ID)
	if err != nil {
		return AuthResult{}, err
	}
	activeRole := defaultActiveRole(roles)
	mfaEnabled := s.isTOTPEnabled(ctx, user.ID)
	rawToken, _, err := s.createSession(ctx, user.ID, activeRole, device, ipHash, false)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{
		Token:       rawToken,
		MFARequired: activeRole.RequiresMFA() || mfaEnabled,
		User: Profile{
			ID:         user.ID,
			Locale:     user.Locale,
			Status:     user.Status,
			ActiveRole: activeRole,
			Roles:      extractRoleNames(roles),
			MFAEnabled: mfaEnabled,
		},
	}, nil
}

// EnrollTOTP creates a TOTP secret and 10 recovery codes, stored encrypted at rest.
func (s *Service) EnrollTOTP(ctx context.Context, userID uuid.UUID) (TOTPEnrollment, error) {
	secret, uri, recoveryCodes, err := GenerateTOTP(userID.String())
	if err != nil {
		return TOTPEnrollment{}, err
	}
	hashedCodes := make([]string, len(recoveryCodes))
	for i, c := range recoveryCodes {
		hashedCodes[i] = HashRecoveryCode(c)
	}
	secretEnc, err := s.cipher.Encrypt(ctx, piiRecordClass, []byte(secret))
	if err != nil {
		return TOTPEnrollment{}, err
	}
	codesJSON, err := json.Marshal(hashedCodes)
	if err != nil {
		return TOTPEnrollment{}, err
	}
	codesEnc, err := s.cipher.Encrypt(ctx, piiRecordClass, codesJSON)
	if err != nil {
		return TOTPEnrollment{}, err
	}
	if _, err := s.store.UpsertMFAFactor(ctx, MFAFactorRecord{
		UserID:           userID,
		Type:             "totp",
		SecretEnc:        secretEnc,
		RecoveryCodesEnc: codesEnc,
	}); err != nil {
		return TOTPEnrollment{}, err
	}
	return TOTPEnrollment{
		Secret:        secret,
		OTPAuthURI:    uri,
		RecoveryCodes: recoveryCodes,
	}, nil
}

// VerifyTOTP validates a TOTP code or single-use recovery code and marks the session MFA-verified.
func (s *Service) VerifyTOTP(ctx context.Context, userID, sessionID uuid.UUID, rawToken, code, ipHash string) (AuthResult, error) {
	factor, err := s.store.GetMFAFactor(ctx, userID, "totp")
	if err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	secretBytes, err := s.cipher.Decrypt(ctx, piiRecordClass, factor.SecretEnc)
	if err != nil {
		return AuthResult{}, err
	}
	valid := ValidateTOTP(code, string(secretBytes))
	if !valid && len(factor.RecoveryCodesEnc) > 0 {
		codesBytes, err := s.cipher.Decrypt(ctx, piiRecordClass, factor.RecoveryCodesEnc)
		if err == nil {
			var hashed []string
			if json.Unmarshal(codesBytes, &hashed) == nil {
				matched, remaining := ConsumeRecoveryCode(code, hashed)
				if matched {
					valid = true
					if newRaw, err := json.Marshal(remaining); err == nil {
						if newEnc, err := s.cipher.Encrypt(ctx, piiRecordClass, newRaw); err == nil {
							_ = s.store.UpdateMFARecoveryCodes(ctx, userID, "totp", newEnc)
						}
					}
				}
			}
		}
	}
	if !valid {
		return AuthResult{}, ErrInvalidCredentials
	}

	if factor.VerifiedAt == nil {
		_ = s.store.VerifyMFAFactor(ctx, userID, "totp")
	}
	if err := s.store.MarkSessionMFAVerified(ctx, sessionID); err != nil {
		return AuthResult{}, err
	}
	if rawToken != "" {
		th := hashToken(rawToken)
		if sess, ok, _ := s.cache.GetSession(ctx, th); ok {
			sess.MFAVerified = true
			_ = s.cache.SetSession(ctx, th, sess, time.Until(sess.ExpiresAt))
		}
	}
	profile, err := s.GetProfile(ctx, userID, authz.RoleClient)
	if err != nil {
		return AuthResult{}, err
	}
	if sess, err := s.store.GetSessionByTokenHash(ctx, hashToken(rawToken)); err == nil {
		profile.ActiveRole = sess.ActiveRole
	}
	s.recordAudit(ctx, userID, profile.ActiveRole, "auth.mfa_verified", "session", sessionID.String(), "", ipHash)
	return AuthResult{
		Token:       rawToken,
		MFARequired: false,
		User:        profile,
	}, nil
}

// RequestPasswordReset issues a single-use 30-minute reset token and sends it by email or SMS.
func (s *Service) RequestPasswordReset(ctx context.Context, identifier, channel string) error {
	user, err := s.findUserByIdentifier(ctx, identifier)
	if err != nil {
		return nil // generic non-enumerating response
	}
	rawToken, err := generateOpaqueToken(24)
	if err != nil {
		return err
	}
	expiresAt := s.nowFunc().Add(resetTokenTTL)
	if _, err := s.store.CreatePasswordResetToken(ctx, user.ID, hashToken(rawToken), expiresAt); err != nil {
		return err
	}
	if channel == "sms" && len(user.PhoneEnc) > 0 && s.sms != nil {
		phoneBytes, err := s.cipher.Decrypt(ctx, piiRecordClass, user.PhoneEnc)
		if err == nil {
			_ = s.sms.Send(ctx, string(phoneBytes), fmt.Sprintf("MindWell password reset code: %s (valid 30 mins).", rawToken))
		}
		return nil
	}
	if len(user.EmailEnc) > 0 && s.mailer != nil {
		emailBytes, err := s.cipher.Decrypt(ctx, piiRecordClass, user.EmailEnc)
		if err == nil {
			link := fmt.Sprintf("%s/en/auth/reset?token=%s", s.appURL, rawToken)
			_ = s.mailer.Send(ctx, string(emailBytes), "MindWell account update",
				"Use the following link within 30 minutes to reset your password:\n\n"+link)
		}
	}
	return nil
}

// ConfirmPasswordReset validates the single-use token, updates the password, and revokes all sessions.
func (s *Service) ConfirmPasswordReset(ctx context.Context, rawToken, newPassword, ipHash string) error {
	if len(newPassword) < MinPasswordLength {
		return ErrPasswordTooShort
	}
	if breached, err := s.breach.IsBreached(ctx, newPassword); err == nil && breached {
		return ErrPasswordBreached
	}
	rec, err := s.store.GetPasswordResetTokenByHash(ctx, hashToken(strings.TrimSpace(rawToken)))
	if err != nil || rec.UsedAt != nil || s.nowFunc().After(rec.ExpiresAt) {
		return ErrInvalidResetToken
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.store.UpdateUserPasswordHash(ctx, rec.UserID, hash); err != nil {
		return err
	}
	if err := s.store.MarkPasswordResetTokenUsed(ctx, rec.ID); err != nil {
		return err
	}
	if err := s.LogoutAll(ctx, rec.UserID); err != nil {
		return err
	}
	s.recordAudit(ctx, rec.UserID, authz.RoleClient, "auth.password_reset", "user", rec.UserID.String(), "", ipHash)
	return nil
}

// Authenticate implements httpx.SessionAuthenticator using Redis cache with PostgreSQL fallback.
func (s *Service) Authenticate(ctx context.Context, rawToken string) (httpx.SessionPrincipal, error) {
	tokenHash := hashToken(rawToken)
	now := s.nowFunc()
	sess, ok, err := s.cache.GetSession(ctx, tokenHash)
	if err != nil || !ok {
		sess, err = s.store.GetSessionByTokenHash(ctx, tokenHash)
		if err != nil {
			return httpx.SessionPrincipal{}, ErrInvalidCredentials
		}
	}
	if sess.RevokedAt != nil || now.After(sess.ExpiresAt) {
		_ = s.cache.DeleteSession(ctx, tokenHash)
		return httpx.SessionPrincipal{}, ErrInvalidCredentials
	}
	user, err := s.store.GetUserByID(ctx, sess.UserID)
	if err != nil || user.Status != "active" {
		return httpx.SessionPrincipal{}, ErrInvalidCredentials
	}
	roles, err := s.store.ListUserRoles(ctx, sess.UserID)
	if err != nil {
		return httpx.SessionPrincipal{}, err
	}
	var scopeOrg uuid.UUID
	for _, r := range roles {
		if r.Role == sess.ActiveRole {
			scopeOrg = r.ScopeOrgID
			break
		}
	}
	ttl := sessionTTLForRole(sess.ActiveRole)
	newExp := now.Add(ttl)
	_ = s.store.TouchSession(ctx, sess.ID, newExp)
	sess.ExpiresAt = newExp
	_ = s.cache.SetSession(ctx, tokenHash, sess, ttl)

	return httpx.SessionPrincipal{
		SessionID: sess.ID,
		Actor: authz.Actor{
			UserID:      sess.UserID,
			ActiveRole:  sess.ActiveRole,
			ScopeOrgID:  scopeOrg,
			MFAVerified: sess.MFAVerified,
		},
	}, nil
}

// SwitchRole changes the active role on a session and writes an audit_log entry.
func (s *Service) SwitchRole(ctx context.Context, actor authz.Actor, sessionID uuid.UUID, rawToken string, targetRole authz.Role, ipHash string) (Profile, error) {
	roles, err := s.store.ListUserRoles(ctx, actor.UserID)
	if err != nil {
		return Profile{}, err
	}
	hasRole := false
	for _, r := range roles {
		if r.Role == targetRole {
			hasRole = true
			break
		}
	}
	if !hasRole {
		return Profile{}, ErrRoleNotAssigned
	}
	if targetRole.RequiresMFA() && !actor.MFAVerified {
		return Profile{}, ErrMFARequired
	}
	if err := s.store.UpdateSessionActiveRole(ctx, sessionID, targetRole); err != nil {
		return Profile{}, err
	}
	if rawToken != "" {
		th := hashToken(rawToken)
		if sess, ok, _ := s.cache.GetSession(ctx, th); ok {
			sess.ActiveRole = targetRole
			ttl := sessionTTLForRole(targetRole)
			sess.ExpiresAt = s.nowFunc().Add(ttl)
			_ = s.cache.SetSession(ctx, th, sess, ttl)
		}
	}
	s.recordAudit(ctx, actor.UserID, targetRole, "auth.role_switch", "session", sessionID.String(), string(actor.ActiveRole)+"->"+string(targetRole), ipHash)
	return s.GetProfile(ctx, actor.UserID, targetRole)
}

// GetProfile returns the user's non-PHI profile.
func (s *Service) GetProfile(ctx context.Context, userID uuid.UUID, activeRole authz.Role) (Profile, error) {
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return Profile{}, err
	}
	roles, err := s.store.ListUserRoles(ctx, userID)
	if err != nil {
		return Profile{}, err
	}
	return Profile{
		ID:         user.ID,
		Locale:     user.Locale,
		Status:     user.Status,
		ActiveRole: activeRole,
		Roles:      extractRoleNames(roles),
		MFAEnabled: s.isTOTPEnabled(ctx, userID),
	}, nil
}

// UpdateLocale updates the user's preferred locale.
func (s *Service) UpdateLocale(ctx context.Context, userID uuid.UUID, activeRole authz.Role, locale string) (Profile, error) {
	if _, err := s.store.UpdateUserLocale(ctx, userID, normalizeLocale(locale)); err != nil {
		return Profile{}, err
	}
	return s.GetProfile(ctx, userID, activeRole)
}

// ListSessions lists all active sessions for a user.
func (s *Service) ListSessions(ctx context.Context, userID uuid.UUID) ([]SessionRecord, error) {
	return s.store.ListActiveSessionsByUser(ctx, userID)
}

// Logout revokes a single session in DB and cache.
func (s *Service) Logout(ctx context.Context, userID, sessionID uuid.UUID, rawToken string) error {
	if err := s.store.RevokeSession(ctx, sessionID, userID); err != nil {
		return err
	}
	if rawToken != "" {
		_ = s.cache.DeleteSession(ctx, hashToken(rawToken))
	}
	return nil
}

// LogoutAll revokes every active session for a user.
func (s *Service) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	sessions, err := s.store.ListActiveSessionsByUser(ctx, userID)
	if err == nil {
		for _, sess := range sessions {
			_ = s.cache.DeleteSession(ctx, sess.TokenHash)
		}
	}
	return s.store.RevokeAllUserSessions(ctx, userID)
}

func (s *Service) createSession(ctx context.Context, userID uuid.UUID, role authz.Role, device, ipHash string, mfaVerified bool) (string, SessionRecord, error) {
	rawToken, err := generateOpaqueToken(32)
	if err != nil {
		return "", SessionRecord{}, err
	}
	ttl := sessionTTLForRole(role)
	tokenHash := hashToken(rawToken)
	sess, err := s.store.CreateSession(ctx, SessionRecord{
		UserID:      userID,
		TokenHash:   tokenHash,
		ActiveRole:  role,
		Device:      device,
		IPHash:      ipHash,
		MFAVerified: mfaVerified,
		ExpiresAt:   s.nowFunc().Add(ttl),
	})
	if err != nil {
		return "", SessionRecord{}, err
	}
	_ = s.cache.SetSession(ctx, tokenHash, sess, ttl)
	return rawToken, sess, nil
}

func (s *Service) findUserByIdentifier(ctx context.Context, identifier string) (UserRecord, error) {
	trimmed := strings.TrimSpace(identifier)
	if strings.Contains(trimmed, "@") {
		bidx, err := crypto.BlindIndex(s.blindIndexKey, normalizeEmail(trimmed))
		if err != nil {
			return UserRecord{}, err
		}
		return s.store.GetUserByEmailBidx(ctx, bidx)
	}
	bidx, err := crypto.BlindIndex(s.blindIndexKey, normalizePhone(trimmed))
	if err != nil {
		return UserRecord{}, err
	}
	return s.store.GetUserByPhoneBidx(ctx, bidx)
}

func (s *Service) isTOTPEnabled(ctx context.Context, userID uuid.UUID) bool {
	f, err := s.store.GetMFAFactor(ctx, userID, "totp")
	return err == nil && f.VerifiedAt != nil
}

func (s *Service) recordAudit(ctx context.Context, actorID uuid.UUID, role authz.Role, action, entity, entityID, reason, ipHash string) {
	if s.audit == nil {
		return
	}
	_, _ = s.audit.Record(ctx, audit.Input{
		ActorID:   actorID,
		ActorRole: string(role),
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		Reason:    reason,
		IPHash:    ipHash,
	})
}

func sessionTTLForRole(role authz.Role) time.Duration {
	if role.RequiresMFA() {
		return staffSessionTTL
	}
	return clientSessionTTL
}

func defaultActiveRole(roles []RoleRecord) authz.Role {
	if len(roles) == 0 {
		return authz.RoleClient
	}
	for _, r := range roles {
		if r.Role == authz.RoleClient {
			return authz.RoleClient
		}
	}
	return roles[0].Role
}

func extractRoleNames(roles []RoleRecord) []authz.Role {
	out := make([]authz.Role, 0, len(roles))
	for _, r := range roles {
		out = append(out, r.Role)
	}
	return out
}

func normalizeLocale(l string) string {
	switch strings.ToLower(strings.TrimSpace(l)) {
	case "si", "ta":
		return strings.ToLower(strings.TrimSpace(l))
	default:
		return "en"
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizePhone(phone string) string {
	p := strings.TrimSpace(phone)
	p = strings.ReplaceAll(p, " ", "")
	p = strings.ReplaceAll(p, "-", "")
	if p == "" {
		return ""
	}
	if strings.HasPrefix(p, "0") && len(p) == 10 {
		return "+94" + p[1:]
	}
	return p
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func otpCacheKey(phoneBidx, purpose string) string {
	return purpose + ":" + phoneBidx
}

func generateOpaqueToken(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func generateNumericCode(digits int) (string, error) {
	var b strings.Builder
	for i := 0; i < digits; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		b.WriteByte(byte('0' + n.Int64())) //nolint:gosec // n is generated in [0, 9]
	}
	return b.String(), nil
}
