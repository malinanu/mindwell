package admin

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/identity"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func TestAdminAuthorizationSearchConfigAndAudit(t *testing.T) {
	ctx := context.Background()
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
	idStore := identity.NewMemoryStore()
	idCache := identity.NewMemoryCache()
	idSvc := identity.NewService(idStore, idCache, cipher, bidxKey, auditWriter, nil, nil, nil, "")
	consentSvc := consent.NewService(consent.NewMemoryStore(), auditWriter)
	adminStore := NewMemoryStore()
	svc := NewService(adminStore, idStore, idCache, consentSvc, bidxKey, auditWriter)

	// Create a client user
	signupRes, err := idSvc.Signup(ctx, identity.SignupInput{
		Email:    "target@example.com",
		Password: "StrongUniquePassword!99",
		DOBYear:  1993,
		Locale:   "en",
	})
	if err != nil {
		t.Fatalf("Signup: %v", err)
	}

	// Non-admin role is refused
	clientActor := authz.Actor{UserID: signupRes.User.ID, ActiveRole: authz.RoleClient}
	if _, _, _, err := svc.SearchUsers(ctx, clientActor, "target@example.com", "ip"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for client, got %v", err)
	}

	// Staff without MFA is refused
	opsNoMFA := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOpsAdmin, MFAVerified: false}
	if _, _, _, err := svc.SearchUsers(ctx, opsNoMFA, "target@example.com", "ip"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for ops_admin without MFA, got %v", err)
	}

	// Ops admin with MFA can search by blind index and suspend user
	opsAdmin := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOpsAdmin, MFAVerified: true}
	users, _, _, err := svc.SearchUsers(ctx, opsAdmin, "target@example.com", "ip")
	if err != nil || len(users) != 1 || users[0].ID != signupRes.User.ID {
		t.Fatalf("SearchUsers failed: len=%d err=%v", len(users), err)
	}
	if err := svc.SuspendUser(ctx, opsAdmin, signupRes.User.ID, true, "policy_violation", "ip"); err != nil {
		t.Fatalf("SuspendUser: %v", err)
	}

	// Config versioning & role scoping (ops_admin cannot edit keyword_lists; clinical_supervisor can)
	if _, err := svc.UpdateConfig(ctx, opsAdmin, "keyword_lists", map[string]any{"en": []string{"test"}}, "update", "ip"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ops_admin forbidden on keyword_lists, got %v", err)
	}
	supervisor := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleClinicalSupervisor, MFAVerified: true}
	cfg1, err := svc.UpdateConfig(ctx, supervisor, "keyword_lists", map[string]any{"en": []string{"help"}}, "initial", "ip")
	if err != nil || cfg1.Version != 1 {
		t.Fatalf("UpdateConfig v1 failed: %+v err=%v", cfg1, err)
	}
	cfg2, err := svc.UpdateConfig(ctx, supervisor, "keyword_lists", map[string]any{"en": []string{"help", "crisis"}}, "v2", "ip")
	if err != nil || cfg2.Version != 2 {
		t.Fatalf("UpdateConfig v2 failed: %+v err=%v", cfg2, err)
	}

	// QueryAuditLog audits the viewer access itself
	adminStore.SeedAuditEntries(audit.Entry{ID: 1, ActorID: opsAdmin.UserID, ActorRole: "ops_admin", Action: "admin.user_suspend", Entity: "user"})
	entries, err := svc.QueryAuditLog(ctx, opsAdmin, AuditFilter{Limit: 10}, "ip")
	if err != nil || len(entries) != 1 {
		t.Fatalf("QueryAuditLog failed: %v", err)
	}
	allAudit, _ := auditStore.ListAsc(ctx, 100, 0)
	foundViewerAudit := false
	for _, e := range allAudit {
		if e.Action == "admin.audit_log_view" {
			foundViewerAudit = true
		}
	}
	if !foundViewerAudit {
		t.Fatalf("expected admin.audit_log_view audit row")
	}
}
