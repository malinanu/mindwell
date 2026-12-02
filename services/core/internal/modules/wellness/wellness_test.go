package wellness

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/safety"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func TestPHQ9Item9FlagAndEncryptedJournal(t *testing.T) {
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	safetyStore := safety.NewMemoryStore()
	safetySvc := safety.NewService(safetyStore, audit.NewWriter(audit.NewMemoryStore()), nil, nil, nil, nil)
	svc := NewService(cipher, safetySvc)

	client := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleClient}
	res, err := svc.SubmitAssessment(ctx, client, "phq9", []int{1, 1, 1, 1, 1, 1, 1, 1, 2})
	if err != nil || res.Score != 10 || res.Severity != "moderate" {
		t.Fatalf("SubmitAssessment failed: %+v err=%v", res, err)
	}
	flags, _ := safetyStore.ListFlags(ctx, "open")
	if len(flags) != 1 || flags[0].Level != 3 {
		t.Fatalf("expected PHQ-9 item 9 >= 2 to raise Level 3 risk flag")
	}

	if _, err := svc.SaveJournal(ctx, client.UserID, "private reflection", false); err != nil {
		t.Fatalf("SaveJournal: %v", err)
	}
	entries, err := svc.ListJournal(ctx, client.UserID)
	if err != nil || len(entries) != 1 || entries[0].Body != "private reflection" {
		t.Fatalf("ListJournal failed: %+v err=%v", entries, err)
	}
}
