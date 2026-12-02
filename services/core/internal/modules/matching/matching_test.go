package matching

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
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/identity"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/messaging"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/practitioners"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func TestHighRiskClinicalFilterSwitchAndRoomRevocation(t *testing.T) {
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	auditWriter := audit.NewWriter(audit.NewMemoryStore())
	consentStore := consent.NewMemoryStore()
	idStore := identity.NewMemoryStore()
	pracSvc := practitioners.NewService(practitioners.NewMemoryStore(), idStore, consentStore, cipher, nil, nil, auditWriter)
	msgSvc := messaging.NewService(cipher, nil, auditWriter)
	matSvc := NewService(pracSvc, msgSvc, auditWriter)

	officer := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleVerificationOfficer, MFAVerified: true}
	doc, _ := consentStore.PublishDocument(ctx, "practitioner_agreement", "en", "Agreement", "body", officer.UserID)

	// 1 clinical, 1 non-clinical practitioner
	clinID := uuid.New()
	coachID := uuid.New()
	for _, item := range []struct {
		id       uuid.UUID
		name     string
		cat      string
		clinical bool
	}{
		{clinID, "Dr. Silva", "clinical_psychologist", true},
		{coachID, "Coach Perera", "life_coach", false},
	} {
		_, _ = pracSvc.Apply(ctx, authz.Actor{UserID: item.id}, practitioners.Profile{
			DisplayName: item.name, Category: item.cat, IsClinical: item.clinical, Tier: "associate",
			Languages: []string{"en"}, Modalities: []string{"video"}, Capacity: 10,
		}, "ip")
		_ = consentStore.RecordAcceptance(ctx, item.id, doc.ID, "ip")
		_, _ = pracSvc.Approve(ctx, officer, item.id, "associate", 90, true, "ok", "ip")
	}

	// High-risk client (risk=3) only gets clinical match
	highRiskMatches, err := matSvc.Suggest(ctx, ClientPreferences{Language: "en", Modality: "video", RiskLevel: 3})
	if err != nil || len(highRiskMatches) != 1 || !highRiskMatches[0].Practitioner.IsClinical {
		t.Fatalf("expected only clinical match for high-risk client, got %+v", highRiskMatches)
	}

	clientID := uuid.New()
	clientActor := authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}
	if _, err := matSvc.Choose(ctx, clientActor, coachID, 3, "ip"); !errors.Is(err, ErrClinicalOnly) {
		t.Fatalf("expected ErrClinicalOnly when choosing non-clinical for risk=3")
	}

	// Choose clinical, then switch -> old room becomes inactive
	a1, err := matSvc.Choose(ctx, clientActor, clinID, 3, "ip")
	if err != nil {
		t.Fatalf("Choose: %v", err)
	}
	a2, err := matSvc.Switch(ctx, clientActor, coachID, "preference", 0, "ip")
	if err != nil || a2.RoomID == a1.RoomID {
		t.Fatalf("Switch failed: %+v err=%v", a2, err)
	}
	if _, err := msgSvc.SendMessage(ctx, authz.Actor{UserID: clinID, ActiveRole: authz.RolePractitioner, MFAVerified: true}, a1.RoomID, "text", "hi", "ip"); !errors.Is(err, messaging.ErrRoomInactive) {
		t.Fatalf("expected old room inactive after switch, got %v", err)
	}
}

type stubIntakeReader struct {
	prefs map[uuid.UUID]ClientPreferences
}

func (s stubIntakeReader) LatestPreferences(_ context.Context, actor authz.Actor, _ string) (ClientPreferences, error) {
	p, ok := s.prefs[actor.UserID]
	if !ok {
		return ClientPreferences{}, errors.New("not found")
	}
	return p, nil
}

func TestMatchingHandlerUsesIntakePreferencesAndRiskLevel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	kek, _ := kms.NewFileKEKProviderFromBytes(bytes.Repeat([]byte{0x42}, 32))
	cipher, _ := crypto.NewEnvelopeCipher(kek, crypto.NewMemoryDEKStore(), 10*time.Minute)
	auditWriter := audit.NewWriter(audit.NewMemoryStore())
	consentStore := consent.NewMemoryStore()
	idStore := identity.NewMemoryStore()
	pracSvc := practitioners.NewService(practitioners.NewMemoryStore(), idStore, consentStore, cipher, nil, nil, auditWriter)
	msgSvc := messaging.NewService(cipher, nil, auditWriter)
	matSvc := NewService(pracSvc, msgSvc, auditWriter)

	officer := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RoleVerificationOfficer, MFAVerified: true}
	doc, _ := consentStore.PublishDocument(ctx, "practitioner_agreement", "en", "Agreement", "body", officer.UserID)

	clinID := uuid.New()
	coachID := uuid.New()
	for _, item := range []struct {
		id       uuid.UUID
		name     string
		cat      string
		clinical bool
		langs    []string
		specs    []string
	}{
		{clinID, "Dr. Nimali", "clinical_psychologist", true, []string{"si", "en"}, []string{"anxiety"}},
		{coachID, "Coach Ruwan", "life_coach", false, []string{"si", "en"}, []string{"anxiety"}},
	} {
		_, _ = pracSvc.Apply(ctx, authz.Actor{UserID: item.id}, practitioners.Profile{
			DisplayName: item.name, Category: item.cat, IsClinical: item.clinical, Tier: "senior",
			Languages: item.langs, Specialties: item.specs, Modalities: []string{"video"}, Capacity: 10,
		}, "ip")
		_ = consentStore.RecordAcceptance(ctx, item.id, doc.ID, "ip")
		_, _ = pracSvc.Approve(ctx, officer, item.id, "senior", 90, true, "ok", "ip")
	}

	clientID := uuid.New()
	prefs := PreferencesFromAnswers(map[string]any{
		"language": "si",
		"modality": "video",
		"reason":   "anxiety",
	}, 2)
	h := NewHandler(matSvc, stubIntakeReader{prefs: map[uuid.UUID]ClientPreferences{clientID: prefs}})

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("mw_actor", authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient})
		c.Next()
	})
	r.GET("/v1/matching/suggestions", h.GetMatchingSuggestions)
	r.POST("/v1/matching/choose", h.PostMatchingChoose)
	r.POST("/v1/matching/switch", h.PostMatchingSwitch)

	// Suggestions should filter out non-clinical coach for riskLevel >= 2 and include reasons
	sugReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/matching/suggestions", nil)
	sugW := httptest.NewRecorder()
	r.ServeHTTP(sugW, sugReq)
	if sugW.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", sugW.Code)
	}
	var sugResp httpx.MatchSuggestionListResponse
	if err := json.Unmarshal(sugW.Body.Bytes(), &sugResp); err != nil {
		t.Fatalf("decode suggestions: %v", err)
	}
	if len(sugResp.Suggestions) != 1 || sugResp.Suggestions[0].Practitioner.Id != clinID {
		t.Fatalf("expected only clinical practitioner for riskLevel=2, got %+v", sugResp.Suggestions)
	}
	if len(sugResp.Suggestions[0].Reasons) < 2 {
		t.Fatalf("expected match reasons from intake preferences, got %+v", sugResp.Suggestions[0].Reasons)
	}

	// Choose non-clinical practitioner should be rejected with 400
	chooseBad := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/matching/choose", strings.NewReader(`{"practitioner_id":"`+coachID.String()+`"}`))
	chooseBad.Header.Set("Content-Type", "application/json")
	chooseBadW := httptest.NewRecorder()
	r.ServeHTTP(chooseBadW, chooseBad)
	if chooseBadW.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 ErrClinicalOnly on choose, got %d body=%s", chooseBadW.Code, chooseBadW.Body.String())
	}

	// Choose clinical succeeds, then Switch to non-clinical is also rejected with 400
	chooseOk := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/matching/choose", strings.NewReader(`{"practitioner_id":"`+clinID.String()+`"}`))
	chooseOk.Header.Set("Content-Type", "application/json")
	chooseOkW := httptest.NewRecorder()
	r.ServeHTTP(chooseOkW, chooseOk)
	if chooseOkW.Code != http.StatusCreated {
		t.Fatalf("expected 201 on clinical choose, got %d body=%s", chooseOkW.Code, chooseOkW.Body.String())
	}

	switchBad := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/matching/switch", strings.NewReader(`{"new_practitioner_id":"`+coachID.String()+`","reason":"trying"}`))
	switchBad.Header.Set("Content-Type", "application/json")
	switchBadW := httptest.NewRecorder()
	r.ServeHTTP(switchBadW, switchBad)
	if switchBadW.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 ErrClinicalOnly on switch, got %d body=%s", switchBadW.Code, switchBadW.Body.String())
	}
}
