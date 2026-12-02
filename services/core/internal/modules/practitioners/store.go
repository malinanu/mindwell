package practitioners

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db/sqlcgen"
)

var (
	ErrNotFound = errors.New("practitioner not found")
)

// Profile represents a practitioner profile and its filterable attributes.
type Profile struct {
	UserID          uuid.UUID
	DisplayName     string
	Category        string
	IsClinical      bool
	Tier            string
	BioByLocale     map[string]string
	YearsExperience int32
	Capacity        int32
	Status          string
	RejectReason    string
	Languages       []string
	Specialties     []string
	Modalities      []string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Credential represents an uploaded verification document.
type Credential struct {
	ID             uuid.UUID
	PractitionerID uuid.UUID
	Type           string
	Issuer         string
	NumberEnc      []byte
	FileKey        string
	CreatedAt      time.Time
}

// DirectoryFilter filters active public practitioner listings.
type DirectoryFilter struct {
	Query     string
	Language  string
	Specialty string
	Modality  string
	Tier      string
	Clinical  *bool
}

// Store abstracts persistence for practitioners, credentials, and reviews.
type Store interface {
	UpsertProfile(ctx context.Context, p Profile) (Profile, error)
	GetProfile(ctx context.Context, userID uuid.UUID) (Profile, error)
	ListByStatus(ctx context.Context, status string) ([]Profile, error)
	SearchActive(ctx context.Context, filter DirectoryFilter) ([]Profile, error)
	Approve(ctx context.Context, userID uuid.UUID, tier string) (Profile, error)
	Reject(ctx context.Context, userID uuid.UUID, reason string) (Profile, error)
	AddCredential(ctx context.Context, c Credential) (Credential, error)
	AddReview(ctx context.Context, practitionerID, reviewerID uuid.UUID, kind string, score int32, notes string) error
}

// PGStore implements Store using sqlcgen.Querier.
type PGStore struct {
	q sqlcgen.Querier
}

// NewPGStore creates a PostgreSQL-backed practitioners Store.
func NewPGStore(q sqlcgen.Querier) *PGStore {
	return &PGStore{q: q}
}

func (s *PGStore) UpsertProfile(ctx context.Context, p Profile) (Profile, error) {
	bioRaw, _ := json.Marshal(p.BioByLocale)
	row, err := s.q.UpsertPractitionerProfile(ctx, sqlcgen.UpsertPractitionerProfileParams{
		UserID:          p.UserID,
		DisplayName:     p.DisplayName,
		Category:        p.Category,
		IsClinical:      p.IsClinical,
		Tier:            p.Tier,
		BioByLocale:     bioRaw,
		YearsExperience: p.YearsExperience,
		Capacity:        p.Capacity,
		Status:          p.Status,
	})
	if err != nil {
		return Profile{}, err
	}
	out := mapProfile(row)
	out.Languages = p.Languages
	out.Specialties = p.Specialties
	out.Modalities = p.Modalities
	return out, nil
}

func (s *PGStore) GetProfile(ctx context.Context, userID uuid.UUID) (Profile, error) {
	row, err := s.q.GetPractitionerProfile(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	if err != nil {
		return Profile{}, err
	}
	return mapProfile(row), nil
}

func (s *PGStore) ListByStatus(ctx context.Context, status string) ([]Profile, error) {
	rows, err := s.q.ListPractitionersByStatus(ctx, status)
	if err != nil {
		return nil, err
	}
	out := make([]Profile, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapProfile(r))
	}
	return out, nil
}

func (s *PGStore) SearchActive(ctx context.Context, filter DirectoryFilter) ([]Profile, error) {
	rows, err := s.q.SearchActivePractitioners(ctx, sqlcgen.SearchActivePractitionersParams{
		Column1: filter.Query,
		Column2: filter.Tier,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Profile, 0, len(rows))
	for _, r := range rows {
		p := mapProfile(r)
		if filter.Clinical != nil && p.IsClinical != *filter.Clinical {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

func (s *PGStore) Approve(ctx context.Context, userID uuid.UUID, tier string) (Profile, error) {
	row, err := s.q.ApprovePractitioner(ctx, sqlcgen.ApprovePractitionerParams{
		UserID: userID,
		Tier:   tier,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	if err != nil {
		return Profile{}, err
	}
	return mapProfile(row), nil
}

func (s *PGStore) Reject(ctx context.Context, userID uuid.UUID, reason string) (Profile, error) {
	row, err := s.q.RejectPractitioner(ctx, sqlcgen.RejectPractitionerParams{
		UserID:       userID,
		RejectReason: pgtype.Text{String: reason, Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrNotFound
	}
	if err != nil {
		return Profile{}, err
	}
	return mapProfile(row), nil
}

func (s *PGStore) AddCredential(ctx context.Context, c Credential) (Credential, error) {
	row, err := s.q.InsertPractitionerCredential(ctx, sqlcgen.InsertPractitionerCredentialParams{
		PractitionerID: c.PractitionerID,
		Type:           c.Type,
		Issuer:         c.Issuer,
		NumberEnc:      c.NumberEnc,
		FileKey:        c.FileKey,
	})
	if err != nil {
		return Credential{}, err
	}
	return Credential{
		ID:             row.ID,
		PractitionerID: row.PractitionerID,
		Type:           row.Type,
		Issuer:         row.Issuer,
		NumberEnc:      row.NumberEnc,
		FileKey:        row.FileKey,
		CreatedAt:      row.CreatedAt,
	}, nil
}

func (s *PGStore) AddReview(ctx context.Context, practitionerID, reviewerID uuid.UUID, kind string, score int32, notes string) error {
	_, err := s.q.InsertPractitionerReview(ctx, sqlcgen.InsertPractitionerReviewParams{
		PractitionerID: practitionerID,
		Kind:           kind,
		Score:          score,
		Notes:          notes,
		ReviewerID:     reviewerID,
	})
	return err
}

func mapProfile(r sqlcgen.PractitionerProfile) Profile {
	bio := map[string]string{}
	_ = json.Unmarshal(r.BioByLocale, &bio)
	return Profile{
		UserID:          r.UserID,
		DisplayName:     r.DisplayName,
		Category:        r.Category,
		IsClinical:      r.IsClinical,
		Tier:            r.Tier,
		BioByLocale:     bio,
		YearsExperience: r.YearsExperience,
		Capacity:        r.Capacity,
		Status:          r.Status,
		RejectReason:    r.RejectReason.String,
		Languages:       []string{},
		Specialties:     []string{},
		Modalities:      []string{},
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
}

// MemoryStore implements Store in memory for unit tests.
type MemoryStore struct {
	mu          sync.Mutex
	profiles    map[uuid.UUID]Profile
	credentials map[uuid.UUID][]Credential
}

// NewMemoryStore creates an in-memory practitioners Store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		profiles:    make(map[uuid.UUID]Profile),
		credentials: make(map[uuid.UUID][]Credential),
	}
}

func (m *MemoryStore) UpsertProfile(_ context.Context, p Profile) (Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	m.profiles[p.UserID] = p
	return p, nil
}

func (m *MemoryStore) GetProfile(_ context.Context, userID uuid.UUID) (Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.profiles[userID]
	if !ok {
		return Profile{}, ErrNotFound
	}
	return p, nil
}

func (m *MemoryStore) ListByStatus(_ context.Context, status string) ([]Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Profile
	for _, p := range m.profiles {
		if status != "" && p.Status != status {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

func (m *MemoryStore) SearchActive(_ context.Context, filter DirectoryFilter) ([]Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Profile
	for _, p := range m.profiles {
		if p.Status != "active" {
			continue
		}
		if filter.Tier != "" && p.Tier != filter.Tier {
			continue
		}
		if filter.Clinical != nil && p.IsClinical != *filter.Clinical {
			continue
		}
		if filter.Query != "" && !strings.Contains(strings.ToLower(p.DisplayName), strings.ToLower(filter.Query)) {
			continue
		}
		if filter.Language != "" && !contains(p.Languages, filter.Language) {
			continue
		}
		if filter.Specialty != "" && !contains(p.Specialties, filter.Specialty) {
			continue
		}
		if filter.Modality != "" && !contains(p.Modalities, filter.Modality) {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

func (m *MemoryStore) Approve(_ context.Context, userID uuid.UUID, tier string) (Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.profiles[userID]
	if !ok {
		return Profile{}, ErrNotFound
	}
	p.Status = "active"
	p.Tier = tier
	p.RejectReason = ""
	p.UpdatedAt = time.Now().UTC()
	m.profiles[userID] = p
	return p, nil
}

func (m *MemoryStore) Reject(_ context.Context, userID uuid.UUID, reason string) (Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.profiles[userID]
	if !ok {
		return Profile{}, ErrNotFound
	}
	p.Status = "rejected"
	p.RejectReason = reason
	p.UpdatedAt = time.Now().UTC()
	m.profiles[userID] = p
	return p, nil
}

func (m *MemoryStore) AddCredential(_ context.Context, c Credential) (Credential, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	c.CreatedAt = time.Now().UTC()
	m.credentials[c.PractitionerID] = append(m.credentials[c.PractitionerID], c)
	return c, nil
}

func (m *MemoryStore) AddReview(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ string, _ int32, _ string) error {
	return nil
}

func contains(list []string, target string) bool {
	for _, item := range list {
		if strings.EqualFold(item, target) {
			return true
		}
	}
	return false
}
