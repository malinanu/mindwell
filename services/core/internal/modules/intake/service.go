package intake

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/consent"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/safety"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
)

const intakeRecordClass = "intake"

var (
	ErrForbidden = errors.New("forbidden: practitioner is not assigned to this client")
	ErrNotFound  = errors.New("intake response not found")
)

// Question defines one localized intake question.
type Question struct {
	ID      string
	Kind    string
	Prompt  string
	Options []string
}

// FormSchema holds the localized intake questionnaire.
type FormSchema struct {
	Version   int
	Locale    string
	Questions []Question
}

// ResponseRecord stores an encrypted intake draft or submission.
type ResponseRecord struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Version     int
	AnswersEnc  []byte
	RiskLevel   int
	Status      string // "draft" or "submitted"
	SubmittedAt *time.Time
	UpdatedAt   time.Time
}

// DecryptedResult is returned to the client or assigned practitioner.
type DecryptedResult struct {
	ID        uuid.UUID
	Version   int
	Status    string
	RiskLevel int
	Answers   map[string]any
	UpdatedAt time.Time
}

// AssignmentChecker verifies whether a practitioner is actively assigned to a client.
type AssignmentChecker func(ctx context.Context, clientID, practitionerID uuid.UUID) bool

// Service manages schema-driven localized intake, risk scoring, and encrypted storage.
type Service struct {
	mu          sync.Mutex
	responses   map[uuid.UUID][]ResponseRecord
	cipher      *crypto.EnvelopeCipher
	consent     *consent.Service
	safety      *safety.Service
	audit       *audit.Writer
	isAssigned  AssignmentChecker
	nowFunc     func() time.Time
}

// NewService constructs an intake Service.
func NewService(
	cipher *crypto.EnvelopeCipher,
	consentSvc *consent.Service,
	safetySvc *safety.Service,
	auditWriter *audit.Writer,
	isAssigned AssignmentChecker,
) *Service {
	if isAssigned == nil {
		isAssigned = func(_ context.Context, _, _ uuid.UUID) bool { return false }
	}
	return &Service{
		responses:  make(map[uuid.UUID][]ResponseRecord),
		cipher:     cipher,
		consent:    consentSvc,
		safety:     safetySvc,
		audit:      auditWriter,
		isAssigned: isAssigned,
		nowFunc:    func() time.Time { return time.Now().UTC() },
	}
}

// SetAssignmentChecker wires the matching assignment check after matching.Service is constructed.
func (s *Service) SetAssignmentChecker(fn AssignmentChecker) {
	s.isAssigned = fn
}

// GetForm returns the localized BetterHelp-style intake form (MW-INT-01).
func (s *Service) GetForm(locale string) FormSchema {
	loc := strings.ToLower(strings.TrimSpace(locale))
	switch loc {
	case "si":
		return FormSchema{
			Version: 1,
			Locale:  "si",
			Questions: []Question{
				{ID: "care_path", Kind: "choice", Prompt: "ඔබ සොයන්නේ කුමන ආකාරයේ සහායක්ද?", Options: []string{"individual", "couples", "young_adult"}},
				{ID: "reason", Kind: "choice", Prompt: "ඔබ උපකාර පතන ප්\u200dරධාන හේතුව කුමක්ද?", Options: []string{"anxiety", "depression", "stress", "relationships", "grief", "family_support"}},
				{ID: "prior_therapy", Kind: "boolean", Prompt: "ඔබ මීට පෙර උපදේශනය ලබාගෙන තිබේද?"},
				{ID: "sleep", Kind: "choice", Prompt: "ඔබේ නින්ද කෙසේද?", Options: []string{"good", "fair", "poor"}},
				{ID: "mood_baseline", Kind: "scale", Prompt: "පසුගිය දින කිහිපය තුළ ඔබේ මනෝභාවය කෙසේද?", Options: []string{"1", "2", "3", "4", "5"}},
				{ID: "therapy_style", Kind: "choice", Prompt: "ඔබ කැමති උපදේශන ශෛලිය කුමක්ද?", Options: []string{"structured", "reflective", "gentle_listener", "practical"}},
				{ID: "self_harm", Kind: "choice", Prompt: "පසුගිය සති 2 තුළ ඔබට ස්වයං-හානි සිතුවිලි ඇති වී තිබේද?", Options: []string{"never", "sometimes", "often", "immediate_risk"}},
				{ID: "language", Kind: "choice", Prompt: "ඔබ සැසි පැවැත්වීමට කැමති භාෂාව", Options: []string{"en", "si", "ta", "any"}},
				{ID: "approach", Kind: "choice", Prompt: "ඔබ කැමති ප්\u200dරවේශය කුමක්ද?", Options: []string{"clinical", "eastern_religious", "coaching", "any"}},
				{ID: "modality", Kind: "choice", Prompt: "කැමති සැසි මාධ්\u200dයය", Options: []string{"text", "voice", "video", "sign_language"}},
				{ID: "gender_pref", Kind: "choice", Prompt: "උපදේශකවරයාගේ ස්ත්\u200dරී/පුරුෂ භාවය පිළිබඳ කැමැත්ත", Options: []string{"no_preference", "female", "male"}},
				{ID: "payment_route", Kind: "choice", Prompt: "ගෙවීම් ක්\u200dරමය", Options: []string{"self", "employer", "sponsored"}},
			},
		}
	case "ta":
		return FormSchema{
			Version: 1,
			Locale:  "ta",
			Questions: []Question{
				{ID: "care_path", Kind: "choice", Prompt: "நீங்கள் எந்த வகையான ஆதரவைத் தேடுகிறீர்கள்?", Options: []string{"individual", "couples", "young_adult"}},
				{ID: "reason", Kind: "choice", Prompt: "நீங்கள் உதவி தேடுவதற்கான முக்கிய காரணம் என்ன?", Options: []string{"anxiety", "depression", "stress", "relationships", "grief", "family_support"}},
				{ID: "prior_therapy", Kind: "boolean", Prompt: "முன்பு ஆலோசனை பெற்றிருக்கிறீர்களா?"},
				{ID: "sleep", Kind: "choice", Prompt: "உங்கள் தூக்கம் எப்படி உள்ளது?", Options: []string{"good", "fair", "poor"}},
				{ID: "mood_baseline", Kind: "scale", Prompt: "கடந்த சில நாட்களில் உங்கள் மனநிலை எப்படி இருந்தது?", Options: []string{"1", "2", "3", "4", "5"}},
				{ID: "therapy_style", Kind: "choice", Prompt: "நீங்கள் விரும்பும் ஆலோசனை முறை எது?", Options: []string{"structured", "reflective", "gentle_listener", "practical"}},
				{ID: "self_harm", Kind: "choice", Prompt: "கடந்த 2 வாரங்களில் சுய-தீங்கு எண்ணங்கள் ஏற்பட்டனவா?", Options: []string{"never", "sometimes", "often", "immediate_risk"}},
				{ID: "language", Kind: "choice", Prompt: "உங்கள் அமர்வுக்கு விருப்பமான மொழி", Options: []string{"en", "si", "ta", "any"}},
				{ID: "approach", Kind: "choice", Prompt: "விரும்பும் அணுகுமுறை", Options: []string{"clinical", "eastern_religious", "coaching", "any"}},
				{ID: "modality", Kind: "choice", Prompt: "விரும்பும் அமர்வு முறை", Options: []string{"text", "voice", "video", "sign_language"}},
				{ID: "gender_pref", Kind: "choice", Prompt: "ஆலோசகர் பாலின விருப்பம்", Options: []string{"no_preference", "female", "male"}},
				{ID: "payment_route", Kind: "choice", Prompt: "கட்டண முறை", Options: []string{"self", "employer", "sponsored"}},
			},
		}
	default:
		return FormSchema{
			Version: 1,
			Locale:  "en",
			Questions: []Question{
				{ID: "care_path", Kind: "choice", Prompt: "What kind of support are you looking for?", Options: []string{"individual", "couples", "young_adult"}},
				{ID: "reason", Kind: "choice", Prompt: "What brings you to MindWell today?", Options: []string{"anxiety", "depression", "stress", "relationships", "grief", "family_support"}},
				{ID: "prior_therapy", Kind: "boolean", Prompt: "Have you been in therapy or counselling before?"},
				{ID: "sleep", Kind: "choice", Prompt: "How has your sleep been lately?", Options: []string{"good", "fair", "poor"}},
				{ID: "mood_baseline", Kind: "scale", Prompt: "How has your overall mood felt over the past few days?", Options: []string{"1", "2", "3", "4", "5"}},
				{ID: "therapy_style", Kind: "choice", Prompt: "What style of guidance feels most helpful right now?", Options: []string{"structured", "reflective", "gentle_listener", "practical"}},
				{ID: "self_harm", Kind: "choice", Prompt: "In the last 2 weeks, have you had thoughts of harming yourself?", Options: []string{"never", "sometimes", "often", "immediate_risk"}},
				{ID: "language", Kind: "choice", Prompt: "Which language do you prefer for your sessions?", Options: []string{"en", "si", "ta", "any"}},
				{ID: "approach", Kind: "choice", Prompt: "Preferred therapeutic or guidance approach", Options: []string{"clinical", "eastern_religious", "coaching", "any"}},
				{ID: "modality", Kind: "choice", Prompt: "Preferred session modality", Options: []string{"text", "voice", "video", "sign_language"}},
				{ID: "gender_pref", Kind: "choice", Prompt: "Do you have a practitioner gender preference?", Options: []string{"no_preference", "female", "male"}},
				{ID: "payment_route", Kind: "choice", Prompt: "How do you plan to pay?", Options: []string{"self", "employer", "sponsored"}},
			},
		}
	}
}

// SaveOrSubmit encrypts intake answers, checks consent gate on submit, and scores risk 0-3 (MW-INT-02..04).
func (s *Service) SaveOrSubmit(ctx context.Context, actor authz.Actor, version int, submit bool, answers map[string]any, locale, ipHash string) (DecryptedResult, error) {
	if submit && s.consent != nil {
		if err := s.consent.RequireCurrentConsent(ctx, actor.UserID, locale); err != nil {
			return DecryptedResult{}, err
		}
	}

	raw, err := json.Marshal(answers)
	if err != nil {
		return DecryptedResult{}, err
	}
	enc, err := s.cipher.Encrypt(ctx, intakeRecordClass, raw)
	if err != nil {
		return DecryptedResult{}, err
	}

	riskLevel := 0
	status := "draft"
	var submittedAt *time.Time
	now := s.nowFunc()
	if submit {
		status = "submitted"
		submittedAt = &now
		riskLevel = ScoreRisk(answers)
		if riskLevel >= 2 && s.safety != nil {
			_, _ = s.safety.RaiseFlag(ctx, actor, actor.UserID, "intake", int32(riskLevel), "intake_risk_screening", ipHash) //nolint:gosec // 0..3
		}
	}

	rec := ResponseRecord{
		ID:          uuid.New(),
		UserID:      actor.UserID,
		Version:     version,
		AnswersEnc:  enc,
		RiskLevel:   riskLevel,
		Status:      status,
		SubmittedAt: submittedAt,
		UpdatedAt:   now,
	}

	s.mu.Lock()
	s.responses[actor.UserID] = append(s.responses[actor.UserID], rec)
	s.mu.Unlock()

	return DecryptedResult{
		ID:        rec.ID,
		Version:   rec.Version,
		Status:    rec.Status,
		RiskLevel: rec.RiskLevel,
		Answers:   answers,
		UpdatedAt: rec.UpdatedAt,
	}, nil
}

// GetLatest retrieves the latest intake response for the client or an assigned practitioner (audited).
func (s *Service) GetLatest(ctx context.Context, actor authz.Actor, clientID uuid.UUID, ipHash string) (DecryptedResult, error) {
	if actor.UserID != clientID {
		if actor.ActiveRole != authz.RolePractitioner || !actor.HasStaffMFA() || !s.isAssigned(ctx, clientID, actor.UserID) {
			s.recordAudit(ctx, actor, "intake.read_denied", "intake", clientID.String(), "unassigned", ipHash)
			return DecryptedResult{}, ErrForbidden
		}
		s.recordAudit(ctx, actor, "intake.read", "intake", clientID.String(), "", ipHash)
	}

	s.mu.Lock()
	list := s.responses[clientID]
	s.mu.Unlock()
	if len(list) == 0 {
		return DecryptedResult{}, ErrNotFound
	}
	latest := list[len(list)-1]
	raw, err := s.cipher.Decrypt(ctx, intakeRecordClass, latest.AnswersEnc)
	if err != nil {
		return DecryptedResult{}, err
	}
	var answers map[string]any
	_ = json.Unmarshal(raw, &answers)

	return DecryptedResult{
		ID:        latest.ID,
		Version:   latest.Version,
		Status:    latest.Status,
		RiskLevel: latest.RiskLevel,
		Answers:   answers,
		UpdatedAt: latest.UpdatedAt,
	}, nil
}

// ScoreRisk maps intake answers to risk level 0..3.
func ScoreRisk(answers map[string]any) int {
	val, _ := answers["self_harm"].(string)
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "immediate_risk":
		return 3
	case "often":
		return 2
	case "sometimes":
		return 1
	default:
		return 0
	}
}

func (s *Service) recordAudit(ctx context.Context, actor authz.Actor, action, entity, entityID, reason, ipHash string) {
	if s.audit == nil {
		return
	}
	_, _ = s.audit.Record(ctx, audit.Input{
		ActorID:   actor.UserID,
		ActorRole: string(actor.ActiveRole),
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		Reason:    reason,
		IPHash:    ipHash,
	})
}
