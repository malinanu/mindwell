package main

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/intake"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func TestIntakeMatchingAdapterScoresDraftHighRiskAnswers(t *testing.T) {
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	auditWriter := audit.NewWriter(audit.NewMemoryStore())
	consentSvc := consent.NewService(consent.NewMemoryStore(), auditWriter)
	intakeSvc := intake.NewService(cipher, consentSvc, nil, auditWriter, nil)

	clientID := uuid.New()
	actor := authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}

	if _, err := intakeSvc.SaveOrSubmit(ctx, actor, 1, false, map[string]any{
		"language":  "si",
		"modality":  "video",
		"reason":    "anxiety",
		"self_harm": "immediate_risk",
	}, "si", "ip"); err != nil {
		t.Fatalf("draft save failed: %v", err)
	}

	adapter := intakeMatchingAdapter{svc: intakeSvc}
	prefs, err := adapter.LatestPreferences(ctx, actor, "ip")
	if err != nil {
		t.Fatalf("LatestPreferences failed: %v", err)
	}
	if prefs.RiskLevel != 3 {
		t.Fatalf("expected RiskLevel=3 for high-risk draft answers, got %d", prefs.RiskLevel)
	}
	if prefs.Language != "si" || prefs.Modality != "video" || prefs.Specialty != "anxiety" {
		t.Fatalf("unexpected preferences: %+v", prefs)
	}
}
