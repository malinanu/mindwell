package matching

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/messaging"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/practitioners"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

var (
	ErrForbidden     = errors.New("forbidden")
	ErrNotFound      = errors.New("assignment not found")
	ErrNoCapacity    = errors.New("practitioner has no remaining capacity")
	ErrClinicalOnly  = errors.New("high-risk clients must be matched to a clinical practitioner")
)

// ClientPreferences captures matching filters from intake.
type ClientPreferences struct {
	Language  string
	Modality  string
	Specialty string
	RiskLevel int
}

// PreferencesFromAnswers maps decrypted intake answers and risk level to ClientPreferences.
func PreferencesFromAnswers(answers map[string]any, riskLevel int) ClientPreferences {
	getStr := func(key string) string {
		if answers == nil {
			return ""
		}
		v, _ := answers[key].(string)
		v = strings.TrimSpace(v)
		if strings.EqualFold(v, "any") || strings.EqualFold(v, "no_preference") {
			return ""
		}
		return v
	}
	return ClientPreferences{
		Language:  getStr("language"),
		Modality:  getStr("modality"),
		Specialty: getStr("reason"),
		RiskLevel: riskLevel,
	}
}

// Suggestion represents one scored match candidate.
type Suggestion struct {
	Practitioner practitioners.Profile
	Score        float64
	Reasons      []string
}

// CareAssignment links a client to a practitioner and messaging room.
type CareAssignment struct {
	ID             uuid.UUID
	ClientID       uuid.UUID
	PractitionerID uuid.UUID
	RoomID         uuid.UUID
	Status         string // "active", "ended", "declined"
	StartedAt      time.Time
	EndedAt        *time.Time
	EndReason      string
}

// Service implements matching suggestions, assignment, switching, and admin reassignment.
type Service struct {
	mu          sync.Mutex
	assignments map[uuid.UUID]CareAssignment
	pracSvc     *practitioners.Service
	msgSvc      *messaging.Service
	audit       *audit.Writer
	nowFunc     func() time.Time
}

// NewService constructs a matching Service.
func NewService(pracSvc *practitioners.Service, msgSvc *messaging.Service, auditWriter *audit.Writer) *Service {
	return &Service{
		assignments: make(map[uuid.UUID]CareAssignment),
		pracSvc:     pracSvc,
		msgSvc:      msgSvc,
		audit:       auditWriter,
		nowFunc:     func() time.Time { return time.Now().UTC() },
	}
}

// IsActivelyAssigned returns true if practitionerID currently has an active assignment for clientID.
func (s *Service) IsActivelyAssigned(_ context.Context, clientID, practitionerID uuid.UUID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.assignments {
		if a.ClientID == clientID && a.PractitionerID == practitionerID && a.Status == "active" {
			return true
		}
	}
	return false
}

// Suggest returns up to 3 active practitioners passing all hard filters (MW-MAT-01).
func (s *Service) Suggest(ctx context.Context, prefs ClientPreferences) ([]Suggestion, error) {
	all, err := s.pracSvc.SearchDirectory(ctx, practitioners.DirectoryFilter{
		Language: prefs.Language,
		Modality: prefs.Modality,
	})
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	activeCounts := make(map[uuid.UUID]int)
	for _, a := range s.assignments {
		if a.Status == "active" {
			activeCounts[a.PractitionerID]++
		}
	}
	s.mu.Unlock()

	var suggestions []Suggestion
	for _, p := range all {
		if p.Status != "active" {
			continue
		}
		if prefs.RiskLevel >= 2 && !p.IsClinical {
			continue // Hard rule: high-risk clients never receive a non-clinical match
		}
		if activeCounts[p.UserID] >= int(p.Capacity) {
			continue
		}

		score := 50.0 + float64(p.YearsExperience)
		var reasons []string
		if p.IsClinical {
			reasons = append(reasons, "verified_clinical")
		}
		if prefs.Language != "" {
			reasons = append(reasons, "language:"+prefs.Language)
		}
		if prefs.Specialty != "" {
			for _, sp := range p.Specialties {
				if strings.EqualFold(sp, prefs.Specialty) {
					score += 25.0
					reasons = append(reasons, "specialty:"+sp)
					break
				}
			}
		}
		suggestions = append(suggestions, Suggestion{
			Practitioner: p,
			Score:        score,
			Reasons:      reasons,
		})
	}

	sort.Slice(suggestions, func(i, j int) bool {
		return suggestions[i].Score > suggestions[j].Score
	})
	if len(suggestions) > 3 {
		suggestions = suggestions[:3]
	}
	return suggestions, nil
}

// Choose assigns a practitioner to the client and creates an encrypted messaging room (MW-MAT-03).
func (s *Service) Choose(ctx context.Context, actor authz.Actor, pracID uuid.UUID, riskLevel int, ipHash string) (CareAssignment, error) {
	prof, err := s.pracSvc.GetPublicProfile(ctx, pracID)
	if err != nil {
		return CareAssignment{}, err
	}
	if riskLevel >= 2 && !prof.IsClinical {
		return CareAssignment{}, ErrClinicalOnly
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	activeCnt := 0
	for id, a := range s.assignments {
		if a.PractitionerID == pracID && a.Status == "active" {
			activeCnt++
		}
		if a.ClientID == actor.UserID && a.Status == "active" {
			now := s.nowFunc()
			a.Status = "ended"
			a.EndedAt = &now
			a.EndReason = "replaced"
			s.assignments[id] = a
			if s.msgSvc != nil && a.RoomID != uuid.Nil {
				s.msgSvc.DeactivateRoom(ctx, a.RoomID)
			}
		}
	}
	if activeCnt >= int(prof.Capacity) {
		return CareAssignment{}, ErrNoCapacity
	}

	var roomID uuid.UUID
	if s.msgSvc != nil {
		room := s.msgSvc.CreateRoom(ctx, actor.UserID, pracID)
		roomID = room.ID
	}

	assign := CareAssignment{
		ID:             uuid.New(),
		ClientID:       actor.UserID,
		PractitionerID: pracID,
		RoomID:         roomID,
		Status:         "active",
		StartedAt:      s.nowFunc(),
	}
	s.assignments[assign.ID] = assign
	s.recordAudit(ctx, actor, "matching.choose", "care_assignment", assign.ID.String(), "", ipHash)
	return assign, nil
}

// Switch ends the client's active assignment, closes the old room, and creates a new assignment/room (MW-MAT-04).
func (s *Service) Switch(ctx context.Context, actor authz.Actor, newPracID uuid.UUID, reason string, riskLevel int, ipHash string) (CareAssignment, error) {
	s.mu.Lock()
	now := s.nowFunc()
	for id, a := range s.assignments {
		if a.ClientID == actor.UserID && a.Status == "active" {
			a.Status = "ended"
			a.EndedAt = &now
			a.EndReason = reason
			s.assignments[id] = a
			if s.msgSvc != nil && a.RoomID != uuid.Nil {
				s.msgSvc.DeactivateRoom(ctx, a.RoomID)
			}
		}
	}
	s.mu.Unlock()

	assign, err := s.Choose(ctx, actor, newPracID, riskLevel, ipHash)
	if err != nil {
		return CareAssignment{}, err
	}
	s.recordAudit(ctx, actor, "matching.switch", "care_assignment", assign.ID.String(), reason, ipHash)
	return assign, nil
}

// AdminReassign allows ops_admin or super_admin to reassign an assignment with an audited reason (MW-ADM-04).
func (s *Service) AdminReassign(ctx context.Context, actor authz.Actor, assignmentID, newPracID uuid.UUID, reason, ipHash string) (CareAssignment, error) {
	if !actor.HasStaffMFA() || (actor.ActiveRole != authz.RoleOpsAdmin && actor.ActiveRole != authz.RoleSuperAdmin) {
		return CareAssignment{}, ErrForbidden
	}
	s.mu.Lock()
	old, ok := s.assignments[assignmentID]
	if !ok {
		s.mu.Unlock()
		return CareAssignment{}, ErrNotFound
	}
	now := s.nowFunc()
	old.Status = "ended"
	old.EndedAt = &now
	old.EndReason = "admin_reassign: " + reason
	s.assignments[assignmentID] = old
	if s.msgSvc != nil && old.RoomID != uuid.Nil {
		s.msgSvc.DeactivateRoom(ctx, old.RoomID)
	}
	s.mu.Unlock()

	clientActor := authz.Actor{UserID: old.ClientID, ActiveRole: authz.RoleClient}
	assign, err := s.Choose(ctx, clientActor, newPracID, 0, ipHash)
	if err != nil {
		return CareAssignment{}, err
	}
	s.recordAudit(ctx, actor, "admin.assignment_reassign", "care_assignment", assign.ID.String(), reason, ipHash)
	return assign, nil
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
