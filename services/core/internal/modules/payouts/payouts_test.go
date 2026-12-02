package payouts

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func TestPayoutCalculationEncryptedBankAndCSVExport(t *testing.T) {
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	svc := NewService(cipher, audit.NewWriter(audit.NewMemoryStore()))

	pracID := uuid.New()
	_ = svc.SaveBankDetails(ctx, authz.Actor{UserID: pracID, ActiveRole: authz.RolePractitioner, MFAVerified: true}, "BOC 12345678")

	if _, err := svc.ViewBankDetails(ctx, authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOpsAdmin, MFAVerified: true}, pracID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ops_admin refused from viewing bank details")
	}
	fin := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleFinanceAdmin, MFAVerified: true}
	if bank, err := svc.ViewBankDetails(ctx, fin, pracID); err != nil || bank != "BOC 12345678" {
		t.Fatalf("finance_admin ViewBankDetails failed: %q err=%v", bank, err)
	}

	items := svc.CalculatePeriod([]SessionInput{{AppointmentID: uuid.New(), PractitionerID: pracID, Tier: "senior", GrossCents: 300000}})
	if len(items) != 1 || items[0].NetCents != 195000 {
		t.Fatalf("unexpected payout calculation: %+v", items)
	}
	csvOut := svc.ExportCSV(items)
	if !strings.Contains(csvOut, "195000") {
		t.Fatalf("expected 195000 in CSV output: %s", csvOut)
	}
}
