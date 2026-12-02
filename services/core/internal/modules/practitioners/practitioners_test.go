package practitioners

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/identity"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/clamav"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/storage"
)

func TestPractitionerOnboardingCredentialScanAgreementAndDirectory(t *testing.T) {
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	objStore := storage.NewMemoryObjectStore(cipher)
	scanner := &clamav.FakeScanner{RejectEICAR: true}
	consentStore := consent.NewMemoryStore()
	idStore := identity.NewMemoryStore()
	auditWriter := audit.NewWriter(audit.NewMemoryStore())

	svc := NewService(NewMemoryStore(), idStore, consentStore, cipher, scanner, objStore, auditWriter)

	pracUserID := uuid.New()
	pracActor := authz.Actor{UserID: pracUserID, ActiveRole: authz.RoleClient}

	// Apply as clinical psychologist
	prof, err := svc.Apply(ctx, pracActor, Profile{
		DisplayName:     "Dr. Nimali Perera",
		Category:        "clinical_psychologist",
		IsClinical:      true,
		Tier:            "senior",
		YearsExperience: 8,
		Languages:       []string{"en", "si"},
		Specialties:     []string{"anxiety", "trauma"},
		Modalities:      []string{"video", "text"},
		BioByLocale:     map[string]string{"en": "Clinical psychologist in Colombo"},
	}, "ip")
	if err != nil || prof.Status != "pending_review" {
		t.Fatalf("Apply failed: %+v err=%v", prof, err)
	}

	// Infected credential rejected
	eicar := base64.StdEncoding.EncodeToString([]byte("X5O!P%@AP[4\\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*"))
	if _, err := svc.UploadCredential(ctx, pracActor, "slmc", "SLMC", "12345", "cert.pdf", eicar, "ip"); !errors.Is(err, clamav.ErrInfected) {
		t.Fatalf("expected ErrInfected, got %v", err)
	}

	// Clean credential encrypted in storage
	cleanB64 := base64.StdEncoding.EncodeToString([]byte("VALID-PDF-BYTES"))
	cred, err := svc.UploadCredential(ctx, pracActor, "slmc", "SLMC", "12345", "cert.pdf", cleanB64, "ip")
	if err != nil {
		t.Fatalf("UploadCredential failed: %v", err)
	}
	rawStored, ok := objStore.RawCiphertext(cred.FileKey)
	if !ok || bytes.Contains(rawStored, []byte("VALID-PDF-BYTES")) {
		t.Fatalf("expected encrypted object in storage")
	}

	// Non-officer cannot approve
	if _, err := svc.Approve(ctx, pracActor, pracUserID, "senior", 90, true, "ok", "ip"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for non-officer")
	}

	// Verification officer cannot approve without signed practitioner_agreement
	officer := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleVerificationOfficer, MFAVerified: true}
	doc, _ := consentStore.PublishDocument(ctx, "practitioner_agreement", "en", "Practitioner Agreement", "terms", officer.UserID)
	if _, err := svc.Approve(ctx, officer, pracUserID, "senior", 90, true, "ok", "ip"); !errors.Is(err, ErrAgreementRequired) {
		t.Fatalf("expected ErrAgreementRequired, got %v", err)
	}

	// Sign agreement and approve
	_ = consentStore.RecordAcceptance(ctx, pracUserID, doc.ID, "ip")
	approved, err := svc.Approve(ctx, officer, pracUserID, "senior", 92, true, "strong case study", "ip")
	if err != nil || approved.Status != "active" {
		t.Fatalf("Approve failed: %+v err=%v", approved, err)
	}

	// Public directory lists active practitioner
	dir, err := svc.SearchDirectory(ctx, DirectoryFilter{Query: "Nimali", Language: "si"})
	if err != nil || len(dir) != 1 {
		t.Fatalf("SearchDirectory failed: len=%d err=%v", len(dir), err)
	}
}
