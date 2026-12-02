package privacy

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

func TestPrivacyExportAndLegalHoldErasure(t *testing.T) {
	ctx := context.Background()
	svc := NewService(audit.NewWriter(audit.NewMemoryStore()))
	client := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleClient}
	admin := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOpsAdmin, MFAVerified: true}

	acc := svc.CreateRequest(ctx, client, "access", "")
	exp, err := svc.BuildExport(ctx, client.UserID, acc.ID)
	if err != nil || exp.ManifestSHA256 == "" {
		t.Fatalf("BuildExport failed: %v", err)
	}

	era := svc.CreateRequest(ctx, client, "erasure", "delete account")
	svc.SetLegalHold(client.UserID, true)
	if _, err := svc.ProcessErasure(ctx, admin, era.ID); !errors.Is(err, ErrLegalHold) {
		t.Fatalf("expected ErrLegalHold")
	}
	svc.SetLegalHold(client.UserID, false)
	done, err := svc.ProcessErasure(ctx, admin, era.ID)
	if err != nil || done.Status != "completed" {
		t.Fatalf("ProcessErasure failed: %+v err=%v", done, err)
	}
}
