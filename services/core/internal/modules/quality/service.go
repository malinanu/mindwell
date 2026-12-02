package quality

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

const minFeedbackForPractitionerView = 5

var ErrInvalidRating = errors.New("rating must be between 1 and 5")

// Feedback represents post-session client feedback (MW-QA-01).
type Feedback struct {
	ID             uuid.UUID
	AppointmentID  uuid.UUID
	PractitionerID uuid.UUID
	Rating         int
	Comment        string
	CreatedAt      time.Time
}

// Complaint represents a client complaint with a 2-business-day SLA (MW-QA-04).
type Complaint struct {
	ID             uuid.UUID
	ClientID       uuid.UUID
	PractitionerID uuid.UUID
	Summary        string
	Status         string
	DueAt          time.Time
}

// Service manages post-session feedback, QA audits, and complaints (MW-QA-01..04).
type Service struct {
	mu         sync.Mutex
	feedback   map[uuid.UUID][]Feedback
	complaints []Complaint
	audit      *audit.Writer
}

// NewService constructs a quality Service.
func NewService(auditWriter *audit.Writer) *Service {
	return &Service{
		feedback: make(map[uuid.UUID][]Feedback),
		audit:    auditWriter,
	}
}

// SubmitFeedback records a 1-5 post-session rating.
func (s *Service) SubmitFeedback(appointmentID, practitionerID uuid.UUID, rating int, comment string) (Feedback, error) {
	if rating < 1 || rating > 5 {
		return Feedback{}, ErrInvalidRating
	}
	fb := Feedback{
		ID: uuid.New(), AppointmentID: appointmentID, PractitionerID: practitionerID,
		Rating: rating, Comment: comment, CreatedAt: time.Now().UTC(),
	}
	s.mu.Lock()
	s.feedback[practitionerID] = append(s.feedback[practitionerID], fb)
	s.mu.Unlock()
	return fb, nil
}

// PractitionerVisibleFeedback suppresses individual feedback below 5 responses (MW-QA-01).
func (s *Service) PractitionerVisibleFeedback(practitionerID uuid.UUID) []Feedback {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.feedback[practitionerID]
	if len(list) < minFeedbackForPractitionerView {
		return nil
	}
	out := make([]Feedback, len(list))
	copy(out, list)
	return out
}

// FileComplaint opens a complaint with a 2-business-day target.
func (s *Service) FileComplaint(ctx context.Context, clientActor authz.Actor, practitionerID uuid.UUID, summary string) Complaint {
	c := Complaint{
		ID: uuid.New(), ClientID: clientActor.UserID, PractitionerID: practitionerID,
		Summary: summary, Status: "open", DueAt: time.Now().UTC().Add(48 * time.Hour),
	}
	s.mu.Lock()
	s.complaints = append(s.complaints, c)
	s.mu.Unlock()
	if s.audit != nil {
		_, _ = s.audit.Record(ctx, audit.Input{
			ActorID: clientActor.UserID, ActorRole: string(clientActor.ActiveRole), Action: "qa.complaint_filed",
			Entity: "practitioner", EntityID: practitionerID.String(),
		})
	}
	return c
}
