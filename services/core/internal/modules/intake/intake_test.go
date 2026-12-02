package intake

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/safety"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func TestIntakeSaveResumeConsentGateRiskScoringAndAuthz(t *testing.T) {
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	auditWriter := audit.NewWriter(audit.NewMemoryStore())
	consentStore := consent.NewMemoryStore()
	consentSvc := consent.NewService(consentStore, auditWriter)
	safetyStore := safety.NewMemoryStore()
	safetySvc := safety.NewService(safetyStore, auditWriter, nil, nil, nil, nil)

	assignedPrac := uuid.New()
	unassignedPrac := uuid.New()
	clientID := uuid.New()

	svc := NewService(cipher, consentSvc, safetySvc, auditWriter, func(_ context.Context, cID, pID uuid.UUID) bool {
		return cID == clientID && pID == assignedPrac
	})
	clientActor := authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}

	// Draft save works before consent
	if _, err := svc.SaveOrSubmit(ctx, clientActor, 1, false, map[string]any{"reason": "anxiety"}, "en", "ip"); err != nil {
		t.Fatalf("draft save failed: %v", err)
	}

	// Submit refused without required consents
	if _, err := svc.SaveOrSubmit(ctx, clientActor, 1, true, map[string]any{"self_harm": "immediate_risk"}, "en", "ip"); !errors.Is(err, consent.ErrConsentRequired) {
		t.Fatalf("expected ErrConsentRequired, got %v", err)
	}

	// Publish & accept required consents
	var docIDs []uuid.UUID
	for _, k := range consent.RequiredClientConsentKinds {
		d, _ := consentStore.PublishDocument(ctx, k, "en", k, "body", uuid.New())
		docIDs = append(docIDs, d.ID)
	}
	_, _ = consentSvc.AcceptConsents(ctx, clientID, authz.RoleClient, docIDs, "ip")

	// Submit with Level 3 risk -> creates risk flag
	res, err := svc.SaveOrSubmit(ctx, clientActor, 1, true, map[string]any{"self_harm": "immediate_risk"}, "en", "ip")
	if err != nil || res.RiskLevel != 3 {
		t.Fatalf("expected risk_level=3, got %+v err=%v", res, err)
	}
	flags, _ := safetyStore.ListFlags(ctx, "open")
	if len(flags) != 1 || flags[0].Level != 3 {
		t.Fatalf("expected Level 3 risk flag created")
	}

	// Unassigned practitioner gets ErrForbidden
	if _, err := svc.GetLatest(ctx, authz.Actor{UserID: unassignedPrac, ActiveRole: authz.RolePractitioner, MFAVerified: true}, clientID, "ip"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for unassigned practitioner")
	}
	// Assigned practitioner can read
	if _, err := svc.GetLatest(ctx, authz.Actor{UserID: assignedPrac, ActiveRole: authz.RolePractitioner, MFAVerified: true}, clientID, "ip"); err != nil {
		t.Fatalf("assigned practitioner read failed: %v", err)
	}
}
