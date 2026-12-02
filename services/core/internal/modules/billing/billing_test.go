package billing

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/entitlements"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
)

func TestPayHereCheckoutNotifyIdempotencyAndConcession(t *testing.T) {
	ctx := context.Background()
	credits := entitlements.NewService()
	svc := NewService(credits, audit.NewWriter(audit.NewMemoryStore()), "1210000", "secret123", "")

	plans := svc.ListPlans()
	if len(plans) == 0 {
		t.Fatalf("expected seeded LKR plans")
	}
	userID := uuid.New()
	svc.AddConcessionCode(ConcessionCode{Code: "STUDENT50", DiscountType: "percent", DiscountValue: 50, MaxUses: 1})

	ord, fields, err := svc.Checkout(ctx, userID, plans[0].ID, "STUDENT50")
	if err != nil {
		t.Fatalf("Checkout: %v", err)
	}
	if fields["hash"] == "" || fields["items"] != "MindWell Wellness Services" {
		t.Fatalf("unexpected PayHere fields: %+v", fields)
	}

	// Tampered md5sig rejected
	if err := svc.HandleNotify(ctx, "1210000", ord.PayHereOrderID, "pay-1", fields["amount"], "LKR", "2", "BADSIG"); !errors.Is(err, ErrInvalidSig) {
		t.Fatalf("expected ErrInvalidSig, got %v", err)
	}

	// Valid notify grants credits once (idempotent on replay)
	sig := ComputeNotifySig("1210000", ord.PayHereOrderID, fields["amount"], "LKR", "2", "secret123")
	if err := svc.HandleNotify(ctx, "1210000", ord.PayHereOrderID, "pay-1", fields["amount"], "LKR", "2", sig); err != nil {
		t.Fatalf("HandleNotify: %v", err)
	}
	if err := svc.HandleNotify(ctx, "1210000", ord.PayHereOrderID, "pay-1", fields["amount"], "LKR", "2", sig); err != nil {
		t.Fatalf("HandleNotify replay: %v", err)
	}
	if bal := credits.GetBalance(ctx, "user", userID).Total; bal != plans[0].Credits {
		t.Fatalf("expected %d credits after idempotent notify, got %d", plans[0].Credits, bal)
	}
}
