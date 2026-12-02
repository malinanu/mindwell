package wellness

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/safety"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/httpx"
)

const journalRecordClass = "journal"

var ErrInvalidAnswers = errors.New("invalid assessment answer count or range")

// AssessmentResult stores a scored PHQ-9 or GAD-7 submission (MW-WEL-02).
type AssessmentResult struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Instrument string
	Score      int
	Severity   string
	TakenAt    time.Time
}

// MoodEntry stores a daily 1-5 mood check-in (MW-WEL-03).
type MoodEntry struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Value     int
	Shared    bool
	CreatedAt time.Time
}

// JournalRecord stores an encrypted private journal entry (MW-WEL-04).
type JournalRecord struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	BodyEnc   []byte
	Shared    bool
	CreatedAt time.Time
}

// DecryptedJournal is returned only to the owning client.
type DecryptedJournal struct {
	ID        uuid.UUID
	Body      string
	Shared    bool
	CreatedAt time.Time
}

// Service implements PHQ-9/GAD-7 scoring, daily mood tracking, and encrypted private journaling.
type Service struct {
	mu          sync.Mutex
	assessments map[uuid.UUID][]AssessmentResult
	moods       map[uuid.UUID][]MoodEntry
	journals    map[uuid.UUID][]JournalRecord
	cipher      *crypto.EnvelopeCipher
	safety      *safety.Service
	nowFunc     func() time.Time
}

// NewService constructs a wellness Service.
func NewService(cipher *crypto.EnvelopeCipher, safetySvc *safety.Service) *Service {
	return &Service{
		assessments: make(map[uuid.UUID][]AssessmentResult),
		moods:       make(map[uuid.UUID][]MoodEntry),
		journals:    make(map[uuid.UUID][]JournalRecord),
		cipher:      cipher,
		safety:      safetySvc,
		nowFunc:     func() time.Time { return time.Now().UTC() },
	}
}

// GetInstrument returns localized PHQ-9 or GAD-7 prompts.
// TODO(MW-Q-09): Confirm formal translation licensing for Sinhala and Tamil PHQ-9/GAD-7 text.
func (s *Service) GetInstrument(instrument, _ string) []string {
	if instrument == "gad7" {
		return []string{
			"Feeling nervous, anxious, or on edge",
			"Not being able to stop or control worrying",
			"Worrying too much about different things",
			"Trouble relaxing",
			"Being so restless that it is hard to sit still",
			"Becoming easily annoyed or irritable",
			"Feeling afraid as if something awful might happen",
		}
	}
	return []string{
		"Little interest or pleasure in doing things",
		"Feeling down, depressed, or hopeless",
		"Trouble falling or staying asleep, or sleeping too much",
		"Feeling tired or having little energy",
		"Poor appetite or overeating",
		"Feeling bad about yourself",
		"Trouble concentrating on things",
		"Moving or speaking slowly or being fidgety/restless",
		"Thoughts that you would be better off dead or of hurting yourself",
	}
}

// SubmitAssessment scores PHQ-9 (9 items, 0-3) or GAD-7 (7 items, 0-3). PHQ-9 item 9 > 0 raises a risk flag.
func (s *Service) SubmitAssessment(ctx context.Context, actor authz.Actor, instrument string, answers []int) (AssessmentResult, error) {
	expectedLen := 9
	if instrument == "gad7" {
		expectedLen = 7
	}
	if len(answers) != expectedLen {
		return AssessmentResult{}, ErrInvalidAnswers
	}
	total := 0
	for _, a := range answers {
		if a < 0 || a > 3 {
			return AssessmentResult{}, ErrInvalidAnswers
		}
		total += a
	}

	if instrument == "phq9" && answers[8] > 0 && s.safety != nil {
		level := int32(2)
		if answers[8] >= 2 {
			level = 3
		}
		_, _ = s.safety.RaiseFlag(ctx, actor, actor.UserID, "assessment", level, "phq9_item9_positive", "")
	}

	res := AssessmentResult{
		ID:         uuid.New(),
		UserID:     actor.UserID,
		Instrument: instrument,
		Score:      total,
		Severity:   severityFor(instrument, total),
		TakenAt:    s.nowFunc(),
	}
	s.mu.Lock()
	s.assessments[actor.UserID] = append(s.assessments[actor.UserID], res)
	s.mu.Unlock()
	return res, nil
}

func severityFor(instrument string, score int) string {
	if instrument == "gad7" {
		switch {
		case score >= 15:
			return "severe"
		case score >= 10:
			return "moderate"
		case score >= 5:
			return "mild"
		default:
			return "minimal"
		}
	}
	switch {
	case score >= 20:
		return "severe"
	case score >= 15:
		return "moderately_severe"
	case score >= 10:
		return "moderate"
	case score >= 5:
		return "mild"
	default:
		return "minimal"
	}
}

// LogMood records a 1-5 mood score.
func (s *Service) LogMood(userID uuid.UUID, value int, shared bool) MoodEntry {
	e := MoodEntry{ID: uuid.New(), UserID: userID, Value: value, Shared: shared, CreatedAt: s.nowFunc()}
	s.mu.Lock()
	s.moods[userID] = append(s.moods[userID], e)
	s.mu.Unlock()
	return e
}

// ListMoods returns mood entries for a user.
func (s *Service) ListMoods(userID uuid.UUID) []MoodEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]MoodEntry, len(s.moods[userID]))
	copy(out, s.moods[userID])
	return out
}

// SaveJournal encrypts and stores a private journal entry.
func (s *Service) SaveJournal(ctx context.Context, userID uuid.UUID, body string, shared bool) (DecryptedJournal, error) {
	enc, err := s.cipher.Encrypt(ctx, journalRecordClass, []byte(body))
	if err != nil {
		return DecryptedJournal{}, err
	}
	rec := JournalRecord{ID: uuid.New(), UserID: userID, BodyEnc: enc, Shared: shared, CreatedAt: s.nowFunc()}
	s.mu.Lock()
	s.journals[userID] = append(s.journals[userID], rec)
	s.mu.Unlock()
	return DecryptedJournal{ID: rec.ID, Body: body, Shared: shared, CreatedAt: rec.CreatedAt}, nil
}

// ListJournal decrypts private journal entries for the owning client only.
func (s *Service) ListJournal(ctx context.Context, userID uuid.UUID) ([]DecryptedJournal, error) {
	s.mu.Lock()
	recs := make([]JournalRecord, len(s.journals[userID]))
	copy(recs, s.journals[userID])
	s.mu.Unlock()

	out := make([]DecryptedJournal, 0, len(recs))
	for _, r := range recs {
		plain, err := s.cipher.Decrypt(ctx, journalRecordClass, r.BodyEnc)
		if err != nil {
			return nil, err
		}
		out = append(out, DecryptedJournal{ID: r.ID, Body: string(plain), Shared: r.Shared, CreatedAt: r.CreatedAt})
	}
	return out, nil
}

// Handler exposes wellness HTTP endpoints.
type Handler struct {
	svc *Service
}

// NewHandler creates a wellness Handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetAssessment(c *gin.Context, instrument httpx.GetAssessmentParamsInstrument, params httpx.GetAssessmentParams) {
	loc := "en"
	if params.Locale != nil {
		loc = string(*params.Locale)
	}
	qs := h.svc.GetInstrument(string(instrument), loc)
	c.JSON(http.StatusOK, httpx.AssessmentFormResponse{
		Instrument: string(instrument),
		Locale:     loc,
		Questions:  qs,
	})
}

func (h *Handler) PostAssessmentResult(c *gin.Context, instrument httpx.PostAssessmentResultParamsInstrument) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.SubmitAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	res, err := h.svc.SubmitAssessment(c.Request.Context(), actor, string(instrument), req.Answers)
	if err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", err.Error(), nil)
		return
	}
	c.JSON(http.StatusCreated, httpx.AssessmentResult{
		Id: res.ID, Instrument: res.Instrument, Score: res.Score, Severity: res.Severity, TakenAt: res.TakenAt,
	})
}

func (h *Handler) GetMood(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	entries := h.svc.ListMoods(actor.UserID)
	out := make([]httpx.MoodEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, httpx.MoodEntry{Id: e.ID, Value: e.Value, Shared: e.Shared, CreatedAt: e.CreatedAt})
	}
	c.JSON(http.StatusOK, httpx.MoodListResponse{Entries: out})
}

func (h *Handler) PostMood(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.CreateMoodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	shared := req.Shared != nil && *req.Shared
	e := h.svc.LogMood(actor.UserID, req.Value, shared)
	c.JSON(http.StatusCreated, httpx.MoodEntry{Id: e.ID, Value: e.Value, Shared: e.Shared, CreatedAt: e.CreatedAt})
}

func (h *Handler) GetJournal(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	entries, err := h.svc.ListJournal(c.Request.Context(), actor.UserID)
	if err != nil {
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to load journal", nil)
		return
	}
	out := make([]httpx.JournalEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, httpx.JournalEntry{Id: e.ID, Body: e.Body, Shared: e.Shared, CreatedAt: e.CreatedAt})
	}
	c.JSON(http.StatusOK, httpx.JournalListResponse{Entries: out})
}

func (h *Handler) PostJournal(c *gin.Context) {
	actor, ok := httpx.ActorFromContext(c)
	if !ok {
		httpx.WriteError(c, http.StatusUnauthorized, "unauthorized", "Authentication required", nil)
		return
	}
	var req httpx.CreateJournalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.WriteError(c, http.StatusBadRequest, "invalid_request", "Invalid request body", nil)
		return
	}
	shared := req.Shared != nil && *req.Shared
	e, err := h.svc.SaveJournal(c.Request.Context(), actor.UserID, req.Body, shared)
	if err != nil {
		httpx.WriteError(c, http.StatusInternalServerError, "internal_error", "Failed to save journal", nil)
		return
	}
	c.JSON(http.StatusCreated, httpx.JournalEntry{Id: e.ID, Body: e.Body, Shared: e.Shared, CreatedAt: e.CreatedAt})
}
