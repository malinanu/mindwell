package matching

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/identity"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/messaging"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/practitioners"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func TestHighRiskClinicalFilterSwitchAndRoomRevocation(t *testing.T) {
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	auditWriter := audit.NewWriter(audit.NewMemoryStore())
	consentStore := consent.NewMemoryStore()
	idStore := identity.NewMemoryStore()
	pracSvc := practitioners.NewService(practitioners.NewMemoryStore(), idStore, consentStore, cipher, nil, nil, auditWriter)
	msgSvc := messaging.NewService(cipher, nil, auditWriter)
	matSvc := NewService(pracSvc, msgSvc, auditWriter)

	officer := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleVerificationOfficer, MFAVerified: true}
	doc, _ := consentStore.PublishDocument(ctx, "practitioner_agreement", "en", "Agreement", "body", officer.UserID)

	// 1 clinical, 1 non-clinical practitioner
	clinID := uuid.New()
	coachID := uuid.New()
	for _, item := range []struct {
		id       uuid.UUID
		name     string
		cat      string
		clinical bool
	}{
		{clinID, "Dr. Silva", "clinical_psychologist", true},
		{coachID, "Coach Perera", "life_coach", false},
	} {
		_, _ = pracSvc.Apply(ctx, authz.Actor{UserID: item.id}, practitioners.Profile{
			DisplayName: item.name, Category: item.cat, IsClinical: item.clinical, Tier: "associate",
			Languages: []string{"en"}, Modalities: []string{"video"}, Capacity: 10,
		}, "ip")
		_ = consentStore.RecordAcceptance(ctx, item.id, doc.ID, "ip")
		_, _ = pracSvc.Approve(ctx, officer, item.id, "associate", 90, true, "ok", "ip")
	}

	// High-risk client (risk=3) only gets clinical match
	highRiskMatches, err := matSvc.Suggest(ctx, ClientPreferences{Language: "en", Modality: "video", RiskLevel: 3})
	if err != nil || len(highRiskMatches) != 1 || !highRiskMatches[0].Practitioner.IsClinical {
		t.Fatalf("expected only clinical match for high-risk client, got %+v", highRiskMatches)
	}

	clientID := uuid.New()
	clientActor := authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}
	if _, err := matSvc.Choose(ctx, clientActor, coachID, 3, "ip"); !errors.Is(err, ErrClinicalOnly) {
		t.Fatalf("expected ErrClinicalOnly when choosing non-clinical for risk=3")
	}

	// Choose clinical, then switch -> old room becomes inactive
	a1, err := matSvc.Choose(ctx, clientActor, clinID, 3, "ip")
	if err != nil {
		t.Fatalf("Choose: %v", err)
	}
	a2, err := matSvc.Switch(ctx, clientActor, coachID, "preference", 0, "ip")
	if err != nil || a2.RoomID == a1.RoomID {
		t.Fatalf("Switch failed: %+v err=%v", a2, err)
	}
	if _, err := msgSvc.SendMessage(ctx, authz.Actor{UserID: clinID, ActiveRole: authz.RolePractitioner, MFAVerified: true}, a1.RoomID, "text", "hi", "ip"); !errors.Is(err, messaging.ErrRoomInactive) {
		t.Fatalf("expected old room inactive after switch, got %v", err)
	}
}
