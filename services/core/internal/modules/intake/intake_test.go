package intake

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/safety"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func TestIntakeSaveResumeConsentGateRiskScoringAndAuthz(t *testing.T) {
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	auditWriter := audit.NewWriter(audit.NewMemoryStore())
	consentStore := consent.NewMemoryStore()
	consentSvc := consent.NewService(consentStore, auditWriter)
	safetyStore := safety.NewMemoryStore()
	safetySvc := safety.NewService(safetyStore, auditWriter, nil, nil, nil, nil)

	assignedPrac := uuid.New()
	unassignedPrac := uuid.New()
	clientID := uuid.New()

	svc := NewService(cipher, consentSvc, safetySvc, auditWriter, func(_ context.Context, cID, pID uuid.UUID) bool {
		return cID == clientID && pID == assignedPrac
	})
	clientActor := authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}

	// Draft save works before consent
	if _, err := svc.SaveOrSubmit(ctx, clientActor, 1, false, map[string]any{"reason": "anxiety"}, "en", "ip"); err != nil {
		t.Fatalf("draft save failed: %v", err)
	}

	// Submit refused without required consents
	if _, err := svc.SaveOrSubmit(ctx, clientActor, 1, true, map[string]any{"self_harm": "immediate_risk"}, "en", "ip"); !errors.Is(err, consent.ErrConsentRequired) {
		t.Fatalf("expected ErrConsentRequired, got %v", err)
	}

	// Publish & accept required consents
	var docIDs []uuid.UUID
	for _, k := range consent.RequiredClientConsentKinds {
		d, _ := consentStore.PublishDocument(ctx, k, "en", k, "body", uuid.New())
		docIDs = append(docIDs, d.ID)
	}
	_, _ = consentSvc.AcceptConsents(ctx, clientID, authz.RoleClient, docIDs, "ip")

	// Submit with Level 3 risk -> creates risk flag
	res, err := svc.SaveOrSubmit(ctx, clientActor, 1, true, map[string]any{"self_harm": "immediate_risk"}, "en", "ip")
	if err != nil || res.RiskLevel != 3 {
		t.Fatalf("expected risk_level=3, got %+v err=%v", res, err)
	}
	flags, _ := safetyStore.ListFlags(ctx, "open")
	if len(flags) != 1 || flags[0].Level != 3 {
		t.Fatalf("expected Level 3 risk flag created")
	}

	// Unassigned practitioner gets ErrForbidden
	if _, err := svc.GetLatest(ctx, authz.Actor{UserID: unassignedPrac, ActiveRole: authz.RolePractitioner, MFAVerified: true}, clientID, "ip"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for unassigned practitioner")
	}
	// Assigned practitioner can read
	if _, err := svc.GetLatest(ctx, authz.Actor{UserID: assignedPrac, ActiveRole: authz.RolePractitioner, MFAVerified: true}, clientID, "ip"); err != nil {
		t.Fatalf("assigned practitioner read failed: %v", err)
	}
}

func TestPublicGetIntakeFormAndLocaleResolution(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	auditWriter := audit.NewWriter(audit.NewMemoryStore())
	consentStore := consent.NewMemoryStore()
	consentSvc := consent.NewService(consentStore, auditWriter)
	svc := NewService(cipher, consentSvc, nil, auditWriter, nil)
	h := NewHandler(svc)

	r := gin.New()
	r.Use(gin.HandlerFunc(httpx.RouteAuthMiddleware(nil)))
	r.GET("/v1/intake/form", func(c *gin.Context) {
		var loc httpx.GetIntakeFormParamsLocale
		if q := c.Query("locale"); q != "" {
			l := httpx.GetIntakeFormParamsLocale(q)
			h.GetIntakeForm(c, httpx.GetIntakeFormParams{Locale: &l})
			return
		}
		_ = loc
		h.GetIntakeForm(c, httpx.GetIntakeFormParams{})
	})

	// Unauthenticated GET /v1/intake/form?locale=si succeeds and includes new conversational fields
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/intake/form?locale=si", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for public GET /v1/intake/form, got %d body=%s", w.Code, w.Body.String())
	}
	var formResp httpx.IntakeFormResponse
	if err := json.Unmarshal(w.Body.Bytes(), &formResp); err != nil {
		t.Fatalf("decode form response: %v", err)
	}
	if formResp.Locale != "si" {
		t.Fatalf("expected locale si, got %s", formResp.Locale)
	}
	seen := map[string]bool{}
	for _, q := range formResp.Questions {
		seen[q.Id] = true
	}
	for _, requiredID := range []string{"care_path", "mood_baseline", "therapy_style", "language", "gender_pref", "self_harm"} {
		if !seen[requiredID] {
			t.Fatalf("expected question %q in GetForm response", requiredID)
		}
	}

	// PostIntakeResponses respects Accept-Language=si for consent check
	clientID := uuid.New()
	var siDocIDs []uuid.UUID
	for _, k := range consent.RequiredClientConsentKinds {
		d, _ := consentStore.PublishDocument(ctx, k, "si", k, "body", uuid.New())
		siDocIDs = append(siDocIDs, d.ID)
	}
	_, _ = consentSvc.AcceptConsents(ctx, clientID, authz.RoleClient, siDocIDs, "ip")

	r2 := gin.New()
	r2.POST("/v1/intake/responses", func(c *gin.Context) {
		c.Set("mw_actor", authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient})
		h.PostIntakeResponses(c)
	})
	postReq := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/intake/responses", strings.NewReader(`{"version":1,"submit":true,"answers":{"care_path":"individual","reason":"anxiety"}}`))
	postReq.Header.Set("Content-Type", "application/json")
	postReq.Header.Set("Accept-Language", "si")
	postW := httptest.NewRecorder()
	r2.ServeHTTP(postW, postReq)
	if postW.Code != http.StatusCreated {
		t.Fatalf("expected 201 when si consents accepted and Accept-Language=si, got %d body=%s", postW.Code, postW.Body.String())
	}
}
