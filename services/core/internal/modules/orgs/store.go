package orgs

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db/sqlcgen"
)

// Store abstracts persistence for organizations, programmes, access codes, and enrolments.
type Store interface {
	CreateOrganization(ctx context.Context, kind, name, billingContact string) (Organization, error)
	GetOrganization(ctx context.Context, id uuid.UUID) (Organization, error)
	CreateProgram(ctx context.Context, orgID uuid.UUID, creditsPerMember int, tierCap, eligMode string, budgetCapCents int64) (Program, error)
	GetProgram(ctx context.Context, id uuid.UUID) (Program, error)
	CreateAccessCode(ctx context.Context, code string, programID uuid.UUID, maxUses int) error
	RedeemAccessCode(ctx context.Context, userID uuid.UUID, code string) (orgKind string, prog Program, err error)
	AddEligibilityHashes(ctx context.Context, programID uuid.UUID, hashes []string) error
	GetUtilisationCounts(ctx context.Context, orgID uuid.UUID) (enrolled int, sessionsUsed int, err error)
}

// PGStore implements Store using sqlcgen.Querier.
type PGStore struct {
	q    sqlcgen.Querier
	pool *pgxpool.Pool
}

// NewPGStore creates a PostgreSQL-backed orgs Store.
func NewPGStore(q sqlcgen.Querier, pool ...*pgxpool.Pool) *PGStore {
	var p *pgxpool.Pool
	if len(pool) > 0 {
		p = pool[0]
	}
	return &PGStore{q: q, pool: p}
}

func (s *PGStore) CreateOrganization(ctx context.Context, kind, name, billingContact string) (Organization, error) {
	row, err := s.q.CreateOrganization(ctx, sqlcgen.CreateOrganizationParams{
		Kind:           kind,
		Name:           name,
		BillingContact: billingContact,
	})
	if err != nil {
		return Organization{}, err
	}
	return Organization{ID: row.ID, Kind: row.Kind, Name: row.Name}, nil
}

func (s *PGStore) GetOrganization(ctx context.Context, id uuid.UUID) (Organization, error) {
	row, err := s.q.GetOrganization(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Organization{}, ErrNotFound
	}
	if err != nil {
		return Organization{}, err
	}
	return Organization{ID: row.ID, Kind: row.Kind, Name: row.Name}, nil
}

func (s *PGStore) CreateProgram(ctx context.Context, orgID uuid.UUID, creditsPerMember int, tierCap, eligMode string, budgetCapCents int64) (Program, error) {
	if _, err := s.GetOrganization(ctx, orgID); err != nil {
		return Program{}, err
	}
	row, err := s.q.CreateOrgProgram(ctx, sqlcgen.CreateOrgProgramParams{
		OrgID:            orgID,
		CreditsPerMember: int32(creditsPerMember), //nolint:gosec // validated positive
		TierCap:          tierCap,
		EligibilityMode:  eligMode,
		BudgetCapCents:   budgetCapCents,
	})
	if err != nil {
		return Program{}, err
	}
	return mapSQLProgram(row), nil
}

func (s *PGStore) GetProgram(ctx context.Context, id uuid.UUID) (Program, error) {
	row, err := s.q.GetOrgProgram(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Program{}, ErrNotFound
	}
	if err != nil {
		return Program{}, err
	}
	return mapSQLProgram(row), nil
}

func (s *PGStore) CreateAccessCode(ctx context.Context, code string, programID uuid.UUID, maxUses int) error {
	_, err := s.q.CreateOrgAccessCode(ctx, sqlcgen.CreateOrgAccessCodeParams{
		Code:      code,
		ProgramID: programID,
		MaxUses:   int32(maxUses), //nolint:gosec // validated positive
	})
	return err
}

func (s *PGStore) RedeemAccessCode(ctx context.Context, userID uuid.UUID, code string) (string, Program, error) {
	norm := strings.ToUpper(strings.TrimSpace(code))
	q := s.q
	var tx pgx.Tx
	if s.pool != nil {
		var err error
		tx, err = s.pool.Begin(ctx)
		if err != nil {
			return "", Program{}, err
		}
		defer func() { _ = tx.Rollback(ctx) }()
		q = sqlcgen.New(tx)
	}
	c, err := q.IncrementOrgAccessCodeUsed(ctx, norm)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", Program{}, ErrInvalidCode
	}
	if err != nil {
		return "", Program{}, err
	}
	progRow, err := q.GetOrgProgram(ctx, c.ProgramID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", Program{}, ErrNotFound
	}
	if err != nil {
		return "", Program{}, err
	}
	orgRow, err := q.GetOrganization(ctx, progRow.OrgID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", Program{}, ErrNotFound
	}
	if err != nil {
		return "", Program{}, err
	}
	estimatedCost := int64(progRow.CreditsPerMember) * 300000
	updatedProg, err := q.IncrementOrgProgramSpent(ctx, sqlcgen.IncrementOrgProgramSpentParams{
		ID:         progRow.ID,
		SpentCents: estimatedCost,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", Program{}, ErrBudgetExceeded
	}
	if err != nil {
		return "", Program{}, err
	}
	if err := q.UpsertOrgEnrollment(ctx, sqlcgen.UpsertOrgEnrollmentParams{
		ProgramID: progRow.ID,
		UserID:    userID,
	}); err != nil {
		return "", Program{}, err
	}
	if tx != nil {
		if err := tx.Commit(ctx); err != nil {
			return "", Program{}, err
		}
	}
	return orgRow.Kind, mapSQLProgram(updatedProg), nil
}

func (s *PGStore) AddEligibilityHashes(ctx context.Context, programID uuid.UUID, hashes []string) error {
	for _, h := range hashes {
		if err := s.q.UpsertOrgEligibilityHash(ctx, sqlcgen.UpsertOrgEligibilityHashParams{
			ProgramID: programID,
			IDBidx:    h,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *PGStore) GetUtilisationCounts(ctx context.Context, orgID uuid.UUID) (int, int, error) {
	enrolled, err := s.q.CountOrgEnrolled(ctx, orgID)
	if err != nil {
		return 0, 0, err
	}
	return int(enrolled), 0, nil
}

func mapSQLProgram(p sqlcgen.OrgProgram) Program {
	return Program{
		ID:               p.ID,
		OrgID:            p.OrgID,
		CreditsPerMember: int(p.CreditsPerMember),
		TierCap:          p.TierCap,
		EligibilityMode:  p.EligibilityMode,
		BudgetCapCents:   p.BudgetCapCents,
		SpentCents:       p.SpentCents,
	}
}

// MemoryStore is an in-memory fallback Store for unit tests.
type MemoryStore struct {
	mu            sync.Mutex
	orgs          map[uuid.UUID]Organization
	programs      map[uuid.UUID]Program
	codes         map[string]AccessCode
	eligHashes    map[uuid.UUID]map[string]bool
	enrollments   map[uuid.UUID]map[uuid.UUID]bool
	sessionsByOrg map[uuid.UUID]int
}

// NewMemoryStore constructs an in-memory orgs Store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		orgs:          make(map[uuid.UUID]Organization),
		programs:      make(map[uuid.UUID]Program),
		codes:         make(map[string]AccessCode),
		eligHashes:    make(map[uuid.UUID]map[string]bool),
		enrollments:   make(map[uuid.UUID]map[uuid.UUID]bool),
		sessionsByOrg: make(map[uuid.UUID]int),
	}
}

func (m *MemoryStore) CreateOrganization(_ context.Context, kind, name, _ string) (Organization, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o := Organization{ID: uuid.New(), Kind: kind, Name: name}
	m.orgs[o.ID] = o
	return o, nil
}

func (m *MemoryStore) GetOrganization(_ context.Context, id uuid.UUID) (Organization, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.orgs[id]
	if !ok {
		return Organization{}, ErrNotFound
	}
	return o, nil
}

func (m *MemoryStore) CreateProgram(_ context.Context, orgID uuid.UUID, creditsPerMember int, tierCap, eligMode string, budgetCapCents int64) (Program, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.orgs[orgID]; !ok {
		return Program{}, ErrNotFound
	}
	p := Program{
		ID: uuid.New(), OrgID: orgID, CreditsPerMember: creditsPerMember,
		TierCap: tierCap, EligibilityMode: eligMode, BudgetCapCents: budgetCapCents,
	}
	m.programs[p.ID] = p
	return p, nil
}

func (m *MemoryStore) GetProgram(_ context.Context, id uuid.UUID) (Program, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.programs[id]
	if !ok {
		return Program{}, ErrNotFound
	}
	return p, nil
}

func (m *MemoryStore) CreateAccessCode(_ context.Context, code string, programID uuid.UUID, maxUses int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.codes[code] = AccessCode{Code: code, ProgramID: programID, MaxUses: maxUses}
	return nil
}

func (m *MemoryStore) RedeemAccessCode(_ context.Context, userID uuid.UUID, code string) (string, Program, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.codes[strings.ToUpper(strings.TrimSpace(code))]
	if !ok || c.UsedCount >= c.MaxUses {
		return "", Program{}, ErrInvalidCode
	}
	prog := m.programs[c.ProgramID]
	org := m.orgs[prog.OrgID]
	estimatedCost := int64(prog.CreditsPerMember) * 300000
	if prog.BudgetCapCents > 0 && prog.SpentCents+estimatedCost > prog.BudgetCapCents {
		return "", Program{}, ErrBudgetExceeded
	}
	c.UsedCount++
	m.codes[c.Code] = c
	prog.SpentCents += estimatedCost
	m.programs[prog.ID] = prog
	if m.enrollments[prog.ID] == nil {
		m.enrollments[prog.ID] = make(map[uuid.UUID]bool)
	}
	m.enrollments[prog.ID][userID] = true
	return org.Kind, prog, nil
}

func (m *MemoryStore) AddEligibilityHashes(_ context.Context, programID uuid.UUID, hashes []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.eligHashes[programID] == nil {
		m.eligHashes[programID] = make(map[string]bool)
	}
	for _, h := range hashes {
		m.eligHashes[programID][h] = true
	}
	return nil
}

func (m *MemoryStore) GetUtilisationCounts(_ context.Context, orgID uuid.UUID) (int, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	enrolled := 0
	for pid, prog := range m.programs {
		if prog.OrgID == orgID {
			enrolled += len(m.enrollments[pid])
		}
	}
	return enrolled, m.sessionsByOrg[orgID], nil
}
