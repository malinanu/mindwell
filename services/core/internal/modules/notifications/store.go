package notifications

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db/sqlcgen"
)

// Preferences represents a user's channel and quiet-hours settings.
type Preferences struct {
	UserID            uuid.UUID
	SMSEnabled        bool
	EmailEnabled      bool
	PushEnabled       bool
	QuietHoursEnabled bool
}

// Record represents a queued or sent notification row (no PHI content).
type Record struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Channel     string
	Template    string
	Locale      string
	Priority    string
	Status      string
	ScheduledAt time.Time
	SentAt      *time.Time
}

// Store abstracts persistence for notifications and preferences.
type Store interface {
	CreateNotification(ctx context.Context, rec Record) (Record, error)
	UpdateNotificationStatus(ctx context.Context, id uuid.UUID, status string, sentAt *time.Time) error
	GetPreferences(ctx context.Context, userID uuid.UUID) (Preferences, error)
	UpsertPreferences(ctx context.Context, prefs Preferences) (Preferences, error)
}

// PGStore implements Store using sqlcgen.Querier.
type PGStore struct {
	q sqlcgen.Querier
}

// NewPGStore creates a PostgreSQL-backed notifications Store.
func NewPGStore(q sqlcgen.Querier) *PGStore {
	return &PGStore{q: q}
}

func (s *PGStore) CreateNotification(ctx context.Context, rec Record) (Record, error) {
	row, err := s.q.CreateNotification(ctx, sqlcgen.CreateNotificationParams{
		UserID:      rec.UserID,
		Channel:     rec.Channel,
		Template:    rec.Template,
		Locale:      rec.Locale,
		Priority:    rec.Priority,
		Status:      rec.Status,
		ScheduledAt: rec.ScheduledAt,
	})
	if err != nil {
		return Record{}, err
	}
	var sent *time.Time
	if row.SentAt.Valid {
		t := row.SentAt.Time
		sent = &t
	}
	return Record{
		ID:          row.ID,
		UserID:      row.UserID,
		Channel:     row.Channel,
		Template:    row.Template,
		Locale:      row.Locale,
		Priority:    row.Priority,
		Status:      row.Status,
		ScheduledAt: row.ScheduledAt,
		SentAt:      sent,
	}, nil
}

func (s *PGStore) UpdateNotificationStatus(ctx context.Context, id uuid.UUID, status string, sentAt *time.Time) error {
	var ts pgtype.Timestamptz
	if sentAt != nil {
		ts = pgtype.Timestamptz{Time: *sentAt, Valid: true}
	}
	return s.q.UpdateNotificationStatus(ctx, sqlcgen.UpdateNotificationStatusParams{
		ID:     id,
		Status: status,
		SentAt: ts,
	})
}

func (s *PGStore) GetPreferences(ctx context.Context, userID uuid.UUID) (Preferences, error) {
	row, err := s.q.GetNotificationPreferences(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Preferences{
			UserID:            userID,
			SMSEnabled:        true,
			EmailEnabled:      true,
			PushEnabled:       true,
			QuietHoursEnabled: true,
		}, nil
	}
	if err != nil {
		return Preferences{}, err
	}
	return Preferences{
		UserID:            row.UserID,
		SMSEnabled:        row.SmsEnabled,
		EmailEnabled:      row.EmailEnabled,
		PushEnabled:       row.PushEnabled,
		QuietHoursEnabled: row.QuietHoursEnabled,
	}, nil
}

func (s *PGStore) UpsertPreferences(ctx context.Context, prefs Preferences) (Preferences, error) {
	row, err := s.q.UpsertNotificationPreferences(ctx, sqlcgen.UpsertNotificationPreferencesParams{
		UserID:            prefs.UserID,
		SmsEnabled:        prefs.SMSEnabled,
		EmailEnabled:      prefs.EmailEnabled,
		PushEnabled:       prefs.PushEnabled,
		QuietHoursEnabled: prefs.QuietHoursEnabled,
	})
	if err != nil {
		return Preferences{}, err
	}
	return Preferences{
		UserID:            row.UserID,
		SMSEnabled:        row.SmsEnabled,
		EmailEnabled:      row.EmailEnabled,
		PushEnabled:       row.PushEnabled,
		QuietHoursEnabled: row.QuietHoursEnabled,
	}, nil
}

// MemoryStore implements Store in memory for tests.
type MemoryStore struct {
	mu      sync.Mutex
	records map[uuid.UUID]Record
	prefs   map[uuid.UUID]Preferences
}

// NewMemoryStore creates an in-memory notifications Store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		records: make(map[uuid.UUID]Record),
		prefs:   make(map[uuid.UUID]Preferences),
	}
}

func (m *MemoryStore) CreateNotification(_ context.Context, rec Record) (Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if rec.ID == uuid.Nil {
		rec.ID = uuid.New()
	}
	m.records[rec.ID] = rec
	return rec, nil
}

func (m *MemoryStore) UpdateNotificationStatus(_ context.Context, id uuid.UUID, status string, sentAt *time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.records[id]
	if !ok {
		return errors.New("notification not found")
	}
	r.Status = status
	r.SentAt = sentAt
	m.records[id] = r
	return nil
}

func (m *MemoryStore) GetPreferences(_ context.Context, userID uuid.UUID) (Preferences, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.prefs[userID]; ok {
		return p, nil
	}
	return Preferences{
		UserID:            userID,
		SMSEnabled:        true,
		EmailEnabled:      true,
		PushEnabled:       true,
		QuietHoursEnabled: true,
	}, nil
}

func (m *MemoryStore) UpsertPreferences(_ context.Context, prefs Preferences) (Preferences, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prefs[prefs.UserID] = prefs
	return prefs, nil
}
