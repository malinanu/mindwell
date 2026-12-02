package messaging

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/safety"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func TestRoomEncryptionMembershipAndKeywordScan(t *testing.T) {
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	auditWriter := audit.NewWriter(audit.NewMemoryStore())
	safetyStore := safety.NewMemoryStore()
	safetySvc := safety.NewService(safetyStore, auditWriter, nil, nil, nil, safety.StaticKeywords{
		ByLocale: map[string][]string{"en": {"hopeless"}},
	})
	svc := NewService(cipher, safetySvc, auditWriter)

	clientID := uuid.New()
	pracID := uuid.New()
	outsiderID := uuid.New()
	room := svc.CreateRoom(ctx, clientID, pracID)

	clientActor := authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}
	pracActor := authz.Actor{UserID: pracID, ActiveRole: authz.RolePractitioner, MFAVerified: true}
	outsiderActor := authz.Actor{UserID: outsiderID, ActiveRole: authz.RolePractitioner, MFAVerified: true}

	// Non-member refused
	if _, err := svc.SendMessage(ctx, outsiderActor, room.ID, "text", "hello", "ip"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for non-member")
	}

	// Client sends message with keyword -> raises safety flag
	if _, err := svc.SendMessage(ctx, clientActor, room.ID, "text", "feeling hopeless today", "ip"); err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	flags, _ := safetyStore.ListFlags(ctx, "open")
	if len(flags) != 1 {
		t.Fatalf("expected keyword risk flag raised")
	}

	// Practitioner reads decrypted message
	msgs, err := svc.ListMessages(ctx, pracActor, room.ID, "ip")
	if err != nil || len(msgs) != 1 || msgs[0].Body != "feeling hopeless today" {
		t.Fatalf("ListMessages failed: %+v err=%v", msgs, err)
	}
}
