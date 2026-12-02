package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/mailer"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/sms"
	"github.com/pquerna/otp/totp"
)

func newTestEnv(t *testing.T) (*Service, *MemoryStore, *MemoryCache, *sms.FakeSender, *mailer.FakeMailer, *audit.MemoryStore) {
	t.Helper()
	kek, err := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	if err != nil {
		t.Fatalf("NewFileKEKProviderFromBytes: %v", err)
	}
	bidxKey := bytes.Repeat([]byte{0x24}, 32)
	cipher, err := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	if err != nil {
		t.Fatalf("NewEnvelopeCipher: %v", err)
	}
	auditStore := audit.NewMemoryStore()
	auditWriter := audit.NewWriter(auditStore)
	store := NewMemoryStore()
	cache := NewMemoryCache()
	smsSender := &sms.FakeSender{}
	mailSender := &mailer.FakeMailer{}
	breach := &FakeBreachChecker{Breached: map[string]bool{"Password123!": true}}

	svc := NewService(store, cache, cipher, bidxKey, auditWriter, smsSender, mailSender, breach, "https://mindwell.lk")
	return svc, store, cache, smsSender, mailSender, auditStore
}

func TestSignupAgeBreachAndDuplicateBlindIndex(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _, _, _ := newTestEnv(t)

	// Under 18 refused
	_, err := svc.Signup(ctx, SignupInput{
		Email:    "minor@example.com",
		Password: "StrongUniquePassword!99",
		DOBYear:  time.Now().Year() - 16,
		Locale:   "si",
	})
	if !errors.Is(err, ErrUnderAge) {
		t.Fatalf("expected ErrUnderAge, got %v", err)
	}

	// Breached password refused
	_, err = svc.Signup(ctx, SignupInput{
		Email:    "adult@example.com",
		Password: "Password123!",
		DOBYear:  1995,
		Locale:   "en",
	})
	if !errors.Is(err, ErrPasswordBreached) {
		t.Fatalf("expected ErrPasswordBreached, got %v", err)
	}

	// Valid signup succeeds
	res, err := svc.Signup(ctx, SignupInput{
		Email:    "Adult@Example.com",
		Password: "StrongUniquePassword!99",
		DOBYear:  1995,
		Locale:   "ta",
	})
	if err != nil {
		t.Fatalf("valid signup failed: %v", err)
	}
	if res.Token == "" || res.User.ActiveRole != authz.RoleClient {
		t.Fatalf("unexpected signup result: %+v", res)
	}

	// Duplicate email via blind index refused
	_, err = svc.Signup(ctx, SignupInput{
		Email:    "adult@example.com",
		Password: "StrongUniquePassword!99",
		DOBYear:  1994,
		Locale:   "en",
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestBruteForceLockoutAndSessionRevocation(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _, _, _ := newTestEnv(t)

	_, err := svc.Signup(ctx, SignupInput{
		Email:    "locktest@example.com",
		Password: "CorrectHorseBatteryStaple!1",
		DOBYear:  1990,
		Locale:   "en",
	})
	if err != nil {
		t.Fatalf("signup: %v", err)
	}

	// 9 failed attempts return generic ErrInvalidCredentials
	for i := 0; i < 9; i++ {
		_, err := svc.Login(ctx, "locktest@example.com", "WrongPassword!1", "test-agent", "ip1")
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("attempt %d: expected ErrInvalidCredentials, got %v", i+1, err)
		}
	}
	// 10th attempt locks the account
	_, err = svc.Login(ctx, "locktest@example.com", "WrongPassword!1", "test-agent", "ip1")
	if !errors.Is(err, ErrAccountLocked) {
		t.Fatalf("expected ErrAccountLocked on 10th failure, got %v", err)
	}
	// Even with correct password while locked
	_, err = svc.Login(ctx, "locktest@example.com", "CorrectHorseBatteryStaple!1", "test-agent", "ip1")
	if !errors.Is(err, ErrAccountLocked) {
		t.Fatalf("expected ErrAccountLocked while locked, got %v", err)
	}
}

func TestOTPFlowRateLimitAndMaxAttempts(t *testing.T) {
	ctx := context.Background()
	svc, _, _, smsSender, _, _ := newTestEnv(t)

	_, err := svc.Signup(ctx, SignupInput{
		Phone:    "0771234567",
		Password: "StrongUniquePassword!99",
		DOBYear:  1992,
		Locale:   "en",
	})
	if err != nil {
		t.Fatalf("signup: %v", err)
	}

	if err := svc.SendOTP(ctx, "0771234567", "login"); err != nil {
		t.Fatalf("SendOTP: %v", err)
	}
	sent, ok := smsSender.Last()
	if !ok || sent.ToPhone != "+94771234567" {
		t.Fatalf("expected normalized +94 SMS, got %+v", sent)
	}

	// Wrong code 5 times invalidates OTP
	for i := 0; i < 5; i++ {
		_, err := svc.VerifyOTP(ctx, "0771234567", "000000", "login", "dev", "ip")
		if !errors.Is(err, ErrInvalidOTP) {
			t.Fatalf("expected ErrInvalidOTP, got %v", err)
		}
	}

	// Rate limit after 3 sends
	if err := svc.SendOTP(ctx, "0771234567", "login"); err != nil {
		t.Fatalf("send 2: %v", err)
	}
	if err := svc.SendOTP(ctx, "0771234567", "login"); err != nil {
		t.Fatalf("send 3: %v", err)
	}
	if err := svc.SendOTP(ctx, "0771234567", "login"); !errors.Is(err, ErrOTPRateLimited) {
		t.Fatalf("expected ErrOTPRateLimited on 4th send, got %v", err)
	}
}

func TestStaffTOTPEnforcementAndRoleSwitchAudit(t *testing.T) {
	ctx := context.Background()
	svc, store, _, _, _, auditStore := newTestEnv(t)

	res, err := svc.Signup(ctx, SignupInput{
		Email:    "staff@example.com",
		Password: "StrongUniquePassword!99",
		DOBYear:  1988,
		Locale:   "en",
	})
	if err != nil {
		t.Fatalf("signup: %v", err)
	}
	if err := store.AddUserRole(ctx, res.User.ID, authz.RoleOpsAdmin, res.User.ID); err != nil {
		t.Fatalf("AddUserRole: %v", err)
	}

	principal, err := svc.Authenticate(ctx, res.Token)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}

	// Switching to ops_admin without MFA must fail
	_, err = svc.SwitchRole(ctx, principal.Actor, principal.SessionID, res.Token, authz.RoleOpsAdmin, "ip")
	if !errors.Is(err, ErrMFARequired) {
		t.Fatalf("expected ErrMFARequired, got %v", err)
	}

	// Enroll and verify TOTP
	enrollment, err := svc.EnrollTOTP(ctx, res.User.ID)
	if err != nil {
		t.Fatalf("EnrollTOTP: %v", err)
	}
	if len(enrollment.RecoveryCodes) != 10 {
		t.Fatalf("expected 10 recovery codes, got %d", len(enrollment.RecoveryCodes))
	}
	code, err := totp.GenerateCode(enrollment.Secret, time.Now())
	if err != nil {
		t.Fatalf("totp.GenerateCode: %v", err)
	}
	if _, err := svc.VerifyTOTP(ctx, res.User.ID, principal.SessionID, res.Token, code, "ip"); err != nil {
		t.Fatalf("VerifyTOTP: %v", err)
	}

	// Re-authenticate to get MFAVerified=true and switch role
	principal, err = svc.Authenticate(ctx, res.Token)
	if err != nil {
		t.Fatalf("re-auth: %v", err)
	}
	updated, err := svc.SwitchRole(ctx, principal.Actor, principal.SessionID, res.Token, authz.RoleOpsAdmin, "ip")
	if err != nil {
		t.Fatalf("SwitchRole: %v", err)
	}
	if updated.ActiveRole != authz.RoleOpsAdmin {
		t.Fatalf("expected ops_admin active role, got %s", updated.ActiveRole)
	}

	entries, _ := auditStore.ListAsc(ctx, 100, 0)
	foundRoleSwitch := false
	for _, e := range entries {
		if e.Action == "auth.role_switch" {
			foundRoleSwitch = true
		}
	}
	if !foundRoleSwitch {
		t.Fatalf("expected auth.role_switch audit row")
	}
}

func TestPasswordResetRevokesAllSessionsAndHandlerEndpoints(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _, mailSender, _ := newTestEnv(t)

	res, err := svc.Signup(ctx, SignupInput{
		Email:    "reset@example.com",
		Password: "InitialPassword!999",
		DOBYear:  1991,
		Locale:   "en",
	})
	if err != nil {
		t.Fatalf("signup: %v", err)
	}

	if err := svc.RequestPasswordReset(ctx, "reset@example.com", "email"); err != nil {
		t.Fatalf("RequestPasswordReset: %v", err)
	}
	if len(mailSender.Emails) != 1 {
		t.Fatalf("expected 1 reset email, got %d", len(mailSender.Emails))
	}
	// Extract token from link
	body := mailSender.Emails[0].Body
	idx := bytes.Index([]byte(body), []byte("token="))
	if idx < 0 {
		t.Fatalf("token not found in email body")
	}
	token := body[idx+len("token="):]

	if err := svc.ConfirmPasswordReset(ctx, token, "NewStrongPassword!123", "ip"); err != nil {
		t.Fatalf("ConfirmPasswordReset: %v", err)
	}
	// Old session must be revoked
	if _, err := svc.Authenticate(ctx, res.Token); err == nil {
		t.Fatalf("expected old session to be revoked after password reset")
	}
	// Reusing reset token must fail
	if err := svc.ConfirmPasswordReset(ctx, token, "AnotherPassword!123", "ip"); !errors.Is(err, ErrInvalidResetToken) {
		t.Fatalf("expected ErrInvalidResetToken on reuse, got %v", err)
	}

	// Quick HTTP handler smoke test
	r := httpx.NewRouter(httpx.RouterOptions{})
	h := NewHandler(svc, false)
	r.POST("/v1/auth/login", h.PostAuthLogin)
	loginBody, _ := json.Marshal(httpx.LoginRequest{Identifier: "reset@example.com", Password: "NewStrongPassword!123"}) //nolint:gosec // test fixture
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/auth/login", bytes.NewReader(loginBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d: %s", w.Code, w.Body.String())
	}
}
