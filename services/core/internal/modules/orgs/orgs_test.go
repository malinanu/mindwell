package orgs

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/entitlements"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

func TestCohortSuppressionBudgetCapAndEnrollment(t *testing.T) {
	ctx := context.Background()
	credits := entitlements.NewService()
	svc := NewService(credits, bytes.Repeat([]byte{0x24}, 32))

	org := svc.CreateOrganization("corporate", "LankaTech")
	ops := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOpsAdmin, MFAVerified: true}
	prog, err := svc.CreateProgram(ctx, ops, org.ID, 2, "senior", "code", 6000000)
	if err != nil {
		t.Fatalf("CreateProgram: %v", err)
	}
	codes, err := svc.GenerateCodes(ctx, ops, prog.ID, 1, 15)
	if err != nil || len(codes) != 1 {
		t.Fatalf("GenerateCodes: %v", err)
	}

	// Enroll 9 users -> utilisation must be suppressed
	for i := 0; i < 9; i++ {
		if err := svc.Enroll(ctx, uuid.New(), codes[0]); err != nil {
			t.Fatalf("Enroll %d: %v", i, err)
		}
	}
	orgAdmin := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOrgAdmin, ScopeOrgID: org.ID, MFAVerified: true}
	rep9, err := svc.GetUtilisation(ctx, orgAdmin, org.ID)
	if err != nil || !rep9.CohortSuppressed || rep9.EnrolledCount != nil {
		t.Fatalf("expected cohort suppressed at 9, got %+v err=%v", rep9, err)
	}

	// 10th user -> cohort_suppressed=false, enrolled_count=10
	tenth := uuid.New()
	if err := svc.Enroll(ctx, tenth, codes[0]); err != nil {
		t.Fatalf("Enroll 10th: %v", err)
	}
	if bal := credits.GetBalance(ctx, "user", tenth).Total; bal != 2 {
		t.Fatalf("expected 2 employer credits granted, got %d", bal)
	}
	rep10, err := svc.GetUtilisation(ctx, orgAdmin, org.ID)
	if err != nil || rep10.CohortSuppressed || *rep10.EnrolledCount != 10 {
		t.Fatalf("expected cohort=10 visible, got %+v err=%v", rep10, err)
	}

	// 11th user exceeds budget cap (6000000 = 10 * 2 * 300000)
	if err := svc.Enroll(ctx, uuid.New(), codes[0]); !errors.Is(err, ErrBudgetExceeded) {
		t.Fatalf("expected ErrBudgetExceeded, got %v", err)
	}
}
