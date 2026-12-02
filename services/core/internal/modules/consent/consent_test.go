package consent

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

func TestConsentGateAndVersioning(t *testing.T) {
	ctx := context.Background()
	auditWriter := audit.NewWriter(audit.NewMemoryStore())
	svc := NewService(NewMemoryStore(), auditWriter)
	adminActor := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleOpsAdmin, MFAVerified: true}
	clientID := uuid.New()

	// Publish v1 of all 4 required documents
	var docIDs []uuid.UUID
	for _, kind := range RequiredClientConsentKinds {
		doc, err := svc.PublishDocument(ctx, adminActor, kind, "en", kind+" title", "body")
		if err != nil {
			t.Fatalf("PublishDocument(%s): %v", kind, err)
		}
		docIDs = append(docIDs, doc.ID)
	}

	// Gate fails before acceptance
	if err := svc.RequireCurrentConsent(ctx, clientID, "en"); !errors.Is(err, ErrConsentRequired) {
		t.Fatalf("expected ErrConsentRequired before acceptance, got %v", err)
	}

	// Accept all v1 documents
	st, err := svc.AcceptConsents(ctx, clientID, authz.RoleClient, docIDs, "ip1")
	if err != nil {
		t.Fatalf("AcceptConsents: %v", err)
	}
	if !st.Complete {
		t.Fatalf("expected complete consent status, missing: %v", st.MissingKinds)
	}
	if err := svc.RequireCurrentConsent(ctx, clientID, "en"); err != nil {
		t.Fatalf("expected RequireCurrentConsent to pass, got %v", err)
	}

	// Publish v2 of terms -> gate must re-prompt
	v2, err := svc.PublishDocument(ctx, adminActor, "terms", "en", "terms v2", "updated")
	if err != nil {
		t.Fatalf("PublishDocument v2: %v", err)
	}
	if v2.Version != 2 {
		t.Fatalf("expected version 2, got %d", v2.Version)
	}
	st2, err := svc.CheckStatus(ctx, clientID, "en")
	if err != nil {
		t.Fatalf("CheckStatus: %v", err)
	}
	if st2.Complete || len(st2.MissingKinds) != 1 || st2.MissingKinds[0] != "terms" {
		t.Fatalf("expected missing [terms], got %+v", st2)
	}
}
