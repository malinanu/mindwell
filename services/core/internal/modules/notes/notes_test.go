package notes

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/scheduling"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func TestClinicalNotesSignAmendAuthzAndDualLegalExport(t *testing.T) {
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	sched := scheduling.NewService(nil, nil, nil)

	clientID := uuid.New()
	pracID := uuid.New()
	supID := uuid.New()
	appt, err := sched.Book(ctx, clientID, pracID, time.Now().UTC().Add(48*time.Hour), time.Now().UTC().Add(49*time.Hour), "video", "n1")
	if err != nil {
		t.Fatalf("Book: %v", err)
	}

	svc := NewService(cipher, sched, audit.NewWriter(audit.NewMemoryStore()), func(_ context.Context, sID, pID uuid.UUID) bool {
		return sID == supID && pID == pracID
	})
	pracActor := authz.Actor{UserID: pracID, ActiveRole: authz.RolePractitioner, MFAVerified: true}
	clientActor := authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}
	supActor := authz.Actor{UserID: supID, ActiveRole: authz.RoleClinicalSupervisor, MFAVerified: true}

	draft, err := svc.SaveDraft(ctx, pracActor, appt.ID, "soap", "S: anxious")
	if err != nil {
		t.Fatalf("SaveDraft: %v", err)
	}
	signed, err := svc.Sign(ctx, pracActor, draft.ID, "ip")
	if err != nil || signed.SignedAt == nil {
		t.Fatalf("Sign failed: %v", err)
	}
	if _, err := svc.Sign(ctx, pracActor, draft.ID, "ip"); !errors.Is(err, ErrAlreadySigned) {
		t.Fatalf("expected ErrAlreadySigned")
	}
	amended, err := svc.Amend(ctx, pracActor, signed.ID, "S: anxious (clarified)", "typo", "ip")
	if err != nil || amended.AmendedFrom == nil {
		t.Fatalf("Amend failed: %+v err=%v", amended, err)
	}

	// Client cannot read clinical notes
	if _, err := svc.ListForClient(ctx, clientActor, clientID, false, "ip"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected client refused from reading notes")
	}
	// Assigned supervisor can read but cannot write
	if list, err := svc.ListForClient(ctx, supActor, clientID, false, "ip"); err != nil || len(list) != 2 {
		t.Fatalf("supervisor read failed: len=%d err=%v", len(list), err)
	}
	if _, err := svc.SaveDraft(ctx, supActor, appt.ID, "soap", "edit"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected supervisor refused from writing notes")
	}

	// Legal export requires two distinct super_admins
	sa1 := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleSuperAdmin, MFAVerified: true}
	sa2 := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleSuperAdmin, MFAVerified: true}
	if _, err := svc.LegalExport(ctx, sa1, sa1, clientID, "ip"); !errors.Is(err, ErrDualApproval) {
		t.Fatalf("expected ErrDualApproval with single super_admin")
	}
	pkg, err := svc.LegalExport(ctx, sa1, sa2, clientID, "ip")
	if err != nil || pkg.ManifestSHA256 == "" || len(pkg.Notes) != 2 {
		t.Fatalf("LegalExport failed: %+v err=%v", pkg, err)
	}
}
