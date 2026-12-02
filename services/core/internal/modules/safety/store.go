package safety

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db/sqlcgen"
)

var (
	ErrNotFound = errors.New("risk flag not found")
	ErrConflict = errors.New("invalid risk flag state transition")
)

// RiskFlag represents a client safety flag.
type RiskFlag struct {
	ID              uuid.UUID
	ClientID        uuid.UUID
	Source          string
	Level           int32
	Status          string
	AssignedTo      uuid.UUID
	EscalationLevel int32
	Outcome         string
	CreatedAt       time.Time
	AcknowledgedAt  *time.Time
	ClosedAt        *time.Time
}

// CrisisAction represents one timestamped action inside crisis_events.
type CrisisAction struct {
	Action      string    `json:"action"`
	Summary     string    `json:"summary"`
	ResponderID uuid.UUID `json:"responder_id"`
	At          time.Time `json:"at"`
}

// CrisisEvent represents the legal timeline for a risk flag.
type CrisisEvent struct {
	ID          uuid.UUID
	ClientID    uuid.UUID
	FlagID      uuid.UUID
	Actions     []CrisisAction
	ResponderID uuid.UUID
	OpenedAt    time.Time
	ClosedAt    *time.Time
	Outcome     string
}

// Store abstracts persistence for safety flags and crisis events.
type Store interface {
	CreateFlag(ctx context.Context, clientID uuid.UUID, source string, level int32, assignedTo uuid.UUID) (RiskFlag, error)
	GetFlag(ctx context.Context, id uuid.UUID) (RiskFlag, error)
	ListFlags(ctx context.Context, status string) ([]RiskFlag, error)
	AcknowledgeFlag(ctx context.Context, id, responderID uuid.UUID) (RiskFlag, error)
	EscalateFlag(ctx context.Context, id uuid.UUID) (RiskFlag, error)
	CloseFlag(ctx context.Context, id uuid.UUID, outcome string) (RiskFlag, error)
	CreateCrisisEvent(ctx context.Context, clientID, flagID uuid.UUID, initialAction CrisisAction) error
	AppendCrisisAction(ctx context.Context, flagID uuid.UUID, action CrisisAction) error
}

// PGStore implements Store using sqlcgen.Querier.
type PGStore struct {
	q sqlcgen.Querier
}

// NewPGStore creates a PostgreSQL-backed safety Store.
func NewPGStore(q sqlcgen.Querier) *PGStore {
	return &PGStore{q: q}
}

func (s *PGStore) CreateFlag(ctx context.Context, clientID uuid.UUID, source string, level int32, assignedTo uuid.UUID) (RiskFlag, error) {
	var assigned pgtype.UUID
	if assignedTo != uuid.Nil {
		assigned = pgtype.UUID{Bytes: assignedTo, Valid: true}
	}
	row, err := s.q.CreateRiskFlag(ctx, sqlcgen.CreateRiskFlagParams{
		ClientID:   clientID,
		Source:     source,
		Level:      level,
		AssignedTo: assigned,
	})
	if err != nil {
		return RiskFlag{}, err
	}
	return mapFlag(row), nil
}

func (s *PGStore) GetFlag(ctx context.Context, id uuid.UUID) (RiskFlag, error) {
	row, err := s.q.GetRiskFlag(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return RiskFlag{}, ErrNotFound
	}
	if err != nil {
		return RiskFlag{}, err
	}
	return mapFlag(row), nil
}

func (s *PGStore) ListFlags(ctx context.Context, status string) ([]RiskFlag, error) {
	rows, err := s.q.ListRiskFlags(ctx, status)
	if err != nil {
		return nil, err
	}
	out := make([]RiskFlag, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapFlag(r))
	}
	return out, nil
}

func (s *PGStore) AcknowledgeFlag(ctx context.Context, id, responderID uuid.UUID) (RiskFlag, error) {
	row, err := s.q.AcknowledgeRiskFlag(ctx, sqlcgen.AcknowledgeRiskFlagParams{
		ID:         id,
		AssignedTo: pgtype.UUID{Bytes: responderID, Valid: responderID != uuid.Nil},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return RiskFlag{}, ErrConflict
	}
	if err != nil {
		return RiskFlag{}, err
	}
	return mapFlag(row), nil
}

func (s *PGStore) EscalateFlag(ctx context.Context, id uuid.UUID) (RiskFlag, error) {
	row, err := s.q.EscalateRiskFlag(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return RiskFlag{}, ErrConflict
	}
	if err != nil {
		return RiskFlag{}, err
	}
	return mapFlag(row), nil
}

func (s *PGStore) CloseFlag(ctx context.Context, id uuid.UUID, outcome string) (RiskFlag, error) {
	row, err := s.q.CloseRiskFlag(ctx, sqlcgen.CloseRiskFlagParams{
		ID:      id,
		Outcome: pgtype.Text{String: outcome, Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return RiskFlag{}, ErrConflict
	}
	if err != nil {
		return RiskFlag{}, err
	}
	return mapFlag(row), nil
}

func (s *PGStore) CreateCrisisEvent(ctx context.Context, clientID, flagID uuid.UUID, initialAction CrisisAction) error {
	raw, err := json.Marshal([]CrisisAction{initialAction})
	if err != nil {
		return err
	}
	var resp pgtype.UUID
	if initialAction.ResponderID != uuid.Nil {
		resp = pgtype.UUID{Bytes: initialAction.ResponderID, Valid: true}
	}
	_, err = s.q.CreateCrisisEvent(ctx, sqlcgen.CreateCrisisEventParams{
		ClientID:    clientID,
		FlagID:      flagID,
		Actions:     raw,
		ResponderID: resp,
	})
	return err
}

func (s *PGStore) AppendCrisisAction(ctx context.Context, flagID uuid.UUID, action CrisisAction) error {
	raw, err := json.Marshal([]CrisisAction{action})
	if err != nil {
		return err
	}
	var resp pgtype.UUID
	if action.ResponderID != uuid.Nil {
		resp = pgtype.UUID{Bytes: action.ResponderID, Valid: true}
	}
	return s.q.AppendCrisisAction(ctx, sqlcgen.AppendCrisisActionParams{
		FlagID:      flagID,
		Column2:     raw,
		ResponderID: resp,
	})
}

func mapFlag(f sqlcgen.RiskFlag) RiskFlag {
	var assigned uuid.UUID
	if f.AssignedTo.Valid {
		assigned = uuid.UUID(f.AssignedTo.Bytes)
	}
	var ackAt, closedAt *time.Time
	if f.AcknowledgedAt.Valid {
		t := f.AcknowledgedAt.Time
		ackAt = &t
	}
	if f.ClosedAt.Valid {
		t := f.ClosedAt.Time
		closedAt = &t
	}
	return RiskFlag{
		ID:              f.ID,
		ClientID:        f.ClientID,
		Source:          f.Source,
		Level:           f.Level,
		Status:          f.Status,
		AssignedTo:      assigned,
		EscalationLevel: f.EscalationLevel,
		Outcome:         f.Outcome.String,
		CreatedAt:       f.CreatedAt,
		AcknowledgedAt:  ackAt,
		ClosedAt:        closedAt,
	}
}

// MemoryStore implements Store in memory for unit tests.
type MemoryStore struct {
	mu     sync.Mutex
	flags  map[uuid.UUID]RiskFlag
	events map[uuid.UUID]CrisisEvent
}

// NewMemoryStore creates an in-memory safety Store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		flags:  make(map[uuid.UUID]RiskFlag),
		events: make(map[uuid.UUID]CrisisEvent),
	}
}

func (m *MemoryStore) CreateFlag(_ context.Context, clientID uuid.UUID, source string, level int32, assignedTo uuid.UUID) (RiskFlag, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := RiskFlag{
		ID:         uuid.New(),
		ClientID:   clientID,
		Source:     source,
		Level:      level,
		Status:     "open",
		AssignedTo: assignedTo,
		CreatedAt:  time.Now().UTC(),
	}
	m.flags[f.ID] = f
	return f, nil
}

func (m *MemoryStore) GetFlag(_ context.Context, id uuid.UUID) (RiskFlag, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.flags[id]
	if !ok {
		return RiskFlag{}, ErrNotFound
	}
	return f, nil
}

func (m *MemoryStore) ListFlags(_ context.Context, status string) ([]RiskFlag, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []RiskFlag
	for _, f := range m.flags {
		if status != "" && f.Status != status {
			continue
		}
		out = append(out, f)
	}
	return out, nil
}

func (m *MemoryStore) AcknowledgeFlag(_ context.Context, id, responderID uuid.UUID) (RiskFlag, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.flags[id]
	if !ok {
		return RiskFlag{}, ErrNotFound
	}
	if f.Status != "open" {
		return RiskFlag{}, ErrConflict
	}
	now := time.Now().UTC()
	f.Status = "acknowledged"
	f.AssignedTo = responderID
	f.AcknowledgedAt = &now
	m.flags[id] = f
	return f, nil
}

func (m *MemoryStore) EscalateFlag(_ context.Context, id uuid.UUID) (RiskFlag, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.flags[id]
	if !ok {
		return RiskFlag{}, ErrNotFound
	}
	if f.Status != "open" {
		return RiskFlag{}, ErrConflict
	}
	f.EscalationLevel++
	m.flags[id] = f
	return f, nil
}

func (m *MemoryStore) CloseFlag(_ context.Context, id uuid.UUID, outcome string) (RiskFlag, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.flags[id]
	if !ok {
		return RiskFlag{}, ErrNotFound
	}
	if f.Status == "closed" {
		return RiskFlag{}, ErrConflict
	}
	now := time.Now().UTC()
	f.Status = "closed"
	f.Outcome = outcome
	f.ClosedAt = &now
	m.flags[id] = f
	return f, nil
}

func (m *MemoryStore) CreateCrisisEvent(_ context.Context, clientID, flagID uuid.UUID, initialAction CrisisAction) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events[flagID] = CrisisEvent{
		ID:          uuid.New(),
		ClientID:    clientID,
		FlagID:      flagID,
		Actions:     []CrisisAction{initialAction},
		ResponderID: initialAction.ResponderID,
		OpenedAt:    time.Now().UTC(),
	}
	return nil
}

func (m *MemoryStore) AppendCrisisAction(_ context.Context, flagID uuid.UUID, action CrisisAction) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ev, ok := m.events[flagID]
	if !ok {
		return ErrNotFound
	}
	ev.Actions = append(ev.Actions, action)
	m.events[flagID] = ev
	return nil
}

// GetCrisisEvent returns the crisis timeline for tests.
func (m *MemoryStore) GetCrisisEvent(flagID uuid.UUID) (CrisisEvent, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ev, ok := m.events[flagID]
	return ev, ok
}
