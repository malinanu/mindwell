package scheduling

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/entitlements"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/notifications"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

const (
	bufferMinutes    = 10
	minNoticeHours   = 12
	maxHorizonDays   = 30
	cancelRefundHrs  = 24
	noShowMinutes    = 15
)

var (
	ErrSlotConflict = errors.New("slot is already booked")
	ErrInvalidSlot  = errors.New("invalid slot or minimum notice not met")
	ErrNotFound     = errors.New("appointment not found")
	ErrForbidden    = errors.New("forbidden")
)

// AvailabilityRule defines a weekly recurring availability block.
type AvailabilityRule struct {
	PractitionerID uuid.UUID
	Weekday        int
	StartMin       int
	EndMin         int
	TZ             string
}

// AvailabilityException marks time off or extra availability.
type AvailabilityException struct {
	PractitionerID uuid.UUID
	StartsAt       time.Time
	EndsAt         time.Time
	Kind           string // "off" or "extra"
}

// Slot represents a bookable time window.
type Slot struct {
	StartsAt time.Time
	EndsAt   time.Time
}

// Appointment represents a booked therapy/counselling session.
type Appointment struct {
	ID             uuid.UUID
	ClientID       uuid.UUID
	PractitionerID uuid.UUID
	StartsAt       time.Time
	EndsAt         time.Time
	Modality       string
	Status         string
	CreditEntry    *entitlements.LedgerEntry
	IdempotencyKey string
	CancelledBy    uuid.UUID
	CancelReason   string
	CreatedAt      time.Time
}

// TierLookup resolves a practitioner's tier for credit validation.
type TierLookup func(ctx context.Context, practitionerID uuid.UUID) string

// Service manages practitioner availability, slot generation, booking, cancellation, and no-shows.
type Service struct {
	mu           sync.Mutex
	rules        map[uuid.UUID][]AvailabilityRule
	exceptions   map[uuid.UUID][]AvailabilityException
	appointments map[uuid.UUID]Appointment
	byIdemKey    map[string]uuid.UUID
	credits      *entitlements.Service
	notif        *notifications.Service
	tierLookup   TierLookup
	nowFunc      func() time.Time
}

// NewService constructs a scheduling Service.
func NewService(credits *entitlements.Service, notif *notifications.Service, tierLookup TierLookup) *Service {
	if tierLookup == nil {
		tierLookup = func(_ context.Context, _ uuid.UUID) string { return "associate" }
	}
	return &Service{
		rules:        make(map[uuid.UUID][]AvailabilityRule),
		exceptions:   make(map[uuid.UUID][]AvailabilityException),
		appointments: make(map[uuid.UUID]Appointment),
		byIdemKey:    make(map[string]uuid.UUID),
		credits:      credits,
		notif:        notif,
		tierLookup:   tierLookup,
		nowFunc:      func() time.Time { return time.Now().UTC() },
	}
}

// SetAvailability replaces a practitioner's weekly availability rules.
func (s *Service) SetAvailability(_ context.Context, pracID uuid.UUID, rules []AvailabilityRule) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range rules {
		rules[i].PractitionerID = pracID
		if rules[i].TZ == "" {
			rules[i].TZ = "Asia/Colombo"
		}
	}
	s.rules[pracID] = rules
}

// AddException adds an off/extra exception window.
func (s *Service) AddException(_ context.Context, ex AvailabilityException) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.exceptions[ex.PractitionerID] = append(s.exceptions[ex.PractitionerID], ex)
}

// GenerateSlots computes bookable 30 or 50-minute slots with 10m buffer, 12h notice, and 30-day horizon.
func (s *Service) GenerateSlots(_ context.Context, pracID uuid.UUID, from, to time.Time, durationMin int) []Slot {
	if durationMin != 30 && durationMin != 50 {
		durationMin = 50
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.nowFunc()
	minStart := now.Add(minNoticeHours * time.Hour)
	maxEnd := now.Add(maxHorizonDays * 24 * time.Hour)
	if from.Before(minStart) {
		from = minStart
	}
	if to.After(maxEnd) || to.IsZero() {
		to = maxEnd
	}
	if !to.After(from) {
		return nil
	}

	rules := s.rules[pracID]
	excs := s.exceptions[pracID]
	var out []Slot

	day := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	for !day.After(to) {
		for _, r := range rules {
			loc, err := time.LoadLocation(r.TZ)
			if err != nil {
				loc = time.FixedZone("Asia/Colombo", 5*3600+30*60)
			}
			localDay := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
			if int(localDay.Weekday()) != r.Weekday {
				continue
			}
			winStart := localDay.Add(time.Duration(r.StartMin) * time.Minute).UTC()
			winEnd := localDay.Add(time.Duration(r.EndMin) * time.Minute).UTC()
			step := time.Duration(durationMin+bufferMinutes) * time.Minute
			dur := time.Duration(durationMin) * time.Minute

			for cur := winStart; !cur.Add(dur).After(winEnd); cur = cur.Add(step) {
				slotEnd := cur.Add(dur)
				if cur.Before(from) || slotEnd.After(to) {
					continue
				}
				if s.hasOverlapLocked(pracID, cur, slotEnd, excs) {
					continue
				}
				out = append(out, Slot{StartsAt: cur, EndsAt: slotEnd})
			}
		}
		day = day.Add(24 * time.Hour)
	}
	return out
}

// Book atomically checks overlap, spends 1 credit, and books the appointment (idempotent).
func (s *Service) Book(ctx context.Context, clientID, pracID uuid.UUID, startsAt, endsAt time.Time, modality, idemKey string) (Appointment, error) {
	if !endsAt.After(startsAt) || startsAt.Before(s.nowFunc().Add(minNoticeHours*time.Hour)) {
		return Appointment{}, ErrInvalidSlot
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if idemKey != "" {
		if existingID, ok := s.byIdemKey[idemKey]; ok {
			return s.appointments[existingID], nil
		}
	}
	if s.hasOverlapLocked(pracID, startsAt, endsAt, s.exceptions[pracID]) {
		return Appointment{}, ErrSlotConflict
	}

	var creditEntry *entitlements.LedgerEntry
	if s.credits != nil {
		tier := s.tierLookup(ctx, pracID)
		spent, err := s.credits.SpendOne(ctx, "user", clientID, tier, "booking", idemKey)
		if err != nil {
			return Appointment{}, err
		}
		creditEntry = &spent
	}

	appt := Appointment{
		ID:             uuid.New(),
		ClientID:       clientID,
		PractitionerID: pracID,
		StartsAt:       startsAt,
		EndsAt:         endsAt,
		Modality:       modality,
		Status:         "booked",
		CreditEntry:    creditEntry,
		IdempotencyKey: idemKey,
		CreatedAt:      s.nowFunc(),
	}
	s.appointments[appt.ID] = appt
	if idemKey != "" {
		s.byIdemKey[idemKey] = appt.ID
	}

	if s.notif != nil {
		_, _ = s.notif.Queue(ctx, clientID, "sms", "session_reminder", "en", notifications.PriorityNormal, "")
	}
	return appt, nil
}

// Cancel cancels an appointment and refunds the credit if >24h before start or practitioner-cancelled.
func (s *Service) Cancel(ctx context.Context, actor authz.Actor, apptID uuid.UUID, reason string) (Appointment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	appt, ok := s.appointments[apptID]
	if !ok {
		return Appointment{}, ErrNotFound
	}
	if actor.UserID != appt.ClientID && actor.UserID != appt.PractitionerID && actor.ActiveRole != authz.RoleOpsAdmin && actor.ActiveRole != authz.RoleSuperAdmin {
		return Appointment{}, ErrForbidden
	}
	appt.Status = "cancelled"
	appt.CancelledBy = actor.UserID
	appt.CancelReason = reason
	s.appointments[apptID] = appt

	isPractitionerCancel := actor.UserID == appt.PractitionerID
	moreThan24h := appt.StartsAt.Sub(s.nowFunc()) > cancelRefundHrs*time.Hour
	if (isPractitionerCancel || moreThan24h) && appt.CreditEntry != nil && s.credits != nil {
		_, _ = s.credits.Refund(ctx, *appt.CreditEntry, appt.ID.String())
	}
	return appt, nil
}

// MarkNoShows marks booked appointments past 15 minutes with no join as no_show (MW-SCH-07).
func (s *Service) MarkNoShows(_ context.Context, joinedAppointments map[uuid.UUID]bool) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	cutoff := s.nowFunc().Add(-noShowMinutes * time.Minute)
	count := 0
	for id, a := range s.appointments {
		if a.Status == "booked" && a.StartsAt.Before(cutoff) && !joinedAppointments[id] {
			a.Status = "no_show"
			s.appointments[id] = a
			count++
		}
	}
	return count
}

// ListForUser lists appointments where the user is client or practitioner.
func (s *Service) ListForUser(_ context.Context, userID uuid.UUID) []Appointment {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Appointment
	for _, a := range s.appointments {
		if a.ClientID == userID || a.PractitionerID == userID {
			out = append(out, a)
		}
	}
	return out
}

// GetAppointment returns an appointment by ID.
func (s *Service) GetAppointment(_ context.Context, id uuid.UUID) (Appointment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.appointments[id]
	if !ok {
		return Appointment{}, ErrNotFound
	}
	return a, nil
}

// CompleteAppointment marks an appointment completed (for payouts/QA).
func (s *Service) CompleteAppointment(_ context.Context, id uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.appointments[id]
	if !ok {
		return ErrNotFound
	}
	a.Status = "completed"
	s.appointments[id] = a
	return nil
}

func (s *Service) hasOverlapLocked(pracID uuid.UUID, start, end time.Time, excs []AvailabilityException) bool {
	for _, ex := range excs {
		if ex.Kind == "off" && start.Before(ex.EndsAt) && end.After(ex.StartsAt) {
			return true
		}
	}
	for _, a := range s.appointments {
		if a.PractitionerID == pracID && a.Status == "booked" && start.Before(a.EndsAt) && end.After(a.StartsAt) {
			return true
		}
	}
	return false
}
