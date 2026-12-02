package supervision

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
)

const supervisionRecordClass = "notes"

var ErrForbidden = errors.New("forbidden")

// SessionLog records an encrypted clinical supervision session (MW-SUP-02).
type SessionLog struct {
	ID             uuid.UUID
	SupervisorID   uuid.UUID
	PractitionerID uuid.UUID
	NotesEnc       []byte
	HeldAt         time.Time
}

// Service manages supervisor-practitioner links and encrypted supervision logs (MW-SUP-01..02).
type Service struct {
	mu       sync.Mutex
	links    map[uuid.UUID]map[uuid.UUID]bool // supervisorID -> practitionerID -> active
	sessions []SessionLog
	cipher   *crypto.EnvelopeCipher
}

// NewService constructs a supervision Service.
func NewService(cipher *crypto.EnvelopeCipher) *Service {
	return &Service{
		links:  make(map[uuid.UUID]map[uuid.UUID]bool),
		cipher: cipher,
	}
}

// SetLink creates or removes a supervisor-to-practitioner link (admin only).
func (s *Service) SetLink(actor authz.Actor, supervisorID, practitionerID uuid.UUID, active bool) error {
	if !actor.HasStaffMFA() || (actor.ActiveRole != authz.RoleOpsAdmin && actor.ActiveRole != authz.RoleSuperAdmin) {
		return ErrForbidden
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.links[supervisorID] == nil {
		s.links[supervisorID] = make(map[uuid.UUID]bool)
	}
	s.links[supervisorID][practitionerID] = active
	return nil
}

// IsSupervisor returns true if supervisorID currently supervises practitionerID.
func (s *Service) IsSupervisor(_ context.Context, supervisorID, practitionerID uuid.UUID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.links[supervisorID] != nil && s.links[supervisorID][practitionerID]
}

// LogSession records an encrypted supervision session note.
func (s *Service) LogSession(ctx context.Context, actor authz.Actor, practitionerID uuid.UUID, notes string) (SessionLog, error) {
	if !actor.HasStaffMFA() || actor.ActiveRole != authz.RoleClinicalSupervisor || !s.IsSupervisor(ctx, actor.UserID, practitionerID) {
		return SessionLog{}, ErrForbidden
	}
	enc, err := s.cipher.Encrypt(ctx, supervisionRecordClass, []byte(notes))
	if err != nil {
		return SessionLog{}, err
	}
	rec := SessionLog{
		ID: uuid.New(), SupervisorID: actor.UserID, PractitionerID: practitionerID,
		NotesEnc: enc, HeldAt: time.Now().UTC(),
	}
	s.mu.Lock()
	s.sessions = append(s.sessions, rec)
	s.mu.Unlock()
	return rec, nil
}
