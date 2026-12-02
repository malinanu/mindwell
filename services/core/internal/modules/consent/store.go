package consent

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

var (
	ErrNotFound  = errors.New("consent document not found")
	ErrImmutable = errors.New("published consent documents are immutable")
)

// Document represents a versioned consent document.
type Document struct {
	ID          uuid.UUID
	Kind        string
	Version     int32
	Locale      string
	Title       string
	BodyMD      string
	EffectiveAt time.Time
	PublishedAt time.Time
	PublishedBy uuid.UUID
}

// AcceptedRecord represents a user's acceptance of a consent document.
type AcceptedRecord struct {
	DocumentID uuid.UUID
	Kind       string
	Version    int32
	Locale     string
	AcceptedAt time.Time
}

// Store abstracts persistence for consent documents and records.
type Store interface {
	PublishDocument(ctx context.Context, kind, locale, title, bodyMD string, publishedBy uuid.UUID) (Document, error)
	ListLatestDocuments(ctx context.Context, kind, locale string) ([]Document, error)
	GetDocumentByID(ctx context.Context, id uuid.UUID) (Document, error)
	RecordAcceptance(ctx context.Context, userID, documentID uuid.UUID, ipHash string) error
	ListActiveUserConsents(ctx context.Context, userID uuid.UUID) ([]AcceptedRecord, error)
}

// PGStore implements Store using sqlcgen.Querier.
type PGStore struct {
	q sqlcgen.Querier
}

// NewPGStore creates a PostgreSQL-backed consent Store.
func NewPGStore(q sqlcgen.Querier) *PGStore {
	return &PGStore{q: q}
}

func (s *PGStore) PublishDocument(ctx context.Context, kind, locale, title, bodyMD string, publishedBy uuid.UUID) (Document, error) {
	var pub pgtype.UUID
	if publishedBy != uuid.Nil {
		pub = pgtype.UUID{Bytes: publishedBy, Valid: true}
	}
	row, err := s.q.PublishConsentDocument(ctx, sqlcgen.PublishConsentDocumentParams{
		Kind:        kind,
		Locale:      locale,
		Title:       title,
		BodyMd:      bodyMD,
		PublishedBy: pub,
	})
	if err != nil {
		return Document{}, err
	}
	return mapDoc(row), nil
}

func (s *PGStore) ListLatestDocuments(ctx context.Context, kind, locale string) ([]Document, error) {
	rows, err := s.q.GetLatestConsentDocuments(ctx, sqlcgen.GetLatestConsentDocumentsParams{
		Column1: kind,
		Column2: locale,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Document, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapDoc(r))
	}
	return out, nil
}

func (s *PGStore) GetDocumentByID(ctx context.Context, id uuid.UUID) (Document, error) {
	row, err := s.q.GetConsentDocumentByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Document{}, ErrNotFound
	}
	if err != nil {
		return Document{}, err
	}
	return mapDoc(row), nil
}

func (s *PGStore) RecordAcceptance(ctx context.Context, userID, documentID uuid.UUID, ipHash string) error {
	_, err := s.q.RecordConsentAcceptance(ctx, sqlcgen.RecordConsentAcceptanceParams{
		UserID:     userID,
		DocumentID: documentID,
		IpHash:     ipHash,
	})
	return err
}

func (s *PGStore) ListActiveUserConsents(ctx context.Context, userID uuid.UUID) ([]AcceptedRecord, error) {
	rows, err := s.q.ListUserActiveConsentRecords(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]AcceptedRecord, 0, len(rows))
	for _, r := range rows {
		out = append(out, AcceptedRecord{
			DocumentID: r.DocumentID,
			Kind:       r.Kind,
			Version:    r.Version,
			Locale:     r.Locale,
			AcceptedAt: r.AcceptedAt,
		})
	}
	return out, nil
}

func mapDoc(d sqlcgen.ConsentDocument) Document {
	var pub uuid.UUID
	if d.PublishedBy.Valid {
		pub = uuid.UUID(d.PublishedBy.Bytes)
	}
	return Document{
		ID:          d.ID,
		Kind:        d.Kind,
		Version:     d.Version,
		Locale:      d.Locale,
		Title:       d.Title,
		BodyMD:      d.BodyMd,
		EffectiveAt: d.EffectiveAt,
		PublishedAt: d.PublishedAt,
		PublishedBy: pub,
	}
}

// MemoryStore implements Store in memory for unit tests.
type MemoryStore struct {
	mu      sync.Mutex
	docs    map[uuid.UUID]Document
	records map[uuid.UUID]map[uuid.UUID]AcceptedRecord
}

// NewMemoryStore creates an in-memory consent Store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		docs:    make(map[uuid.UUID]Document),
		records: make(map[uuid.UUID]map[uuid.UUID]AcceptedRecord),
	}
}

func (m *MemoryStore) PublishDocument(_ context.Context, kind, locale, title, bodyMD string, publishedBy uuid.UUID) (Document, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var maxVer int32
	for _, d := range m.docs {
		if d.Kind == kind && d.Locale == locale && d.Version > maxVer {
			maxVer = d.Version
		}
	}
	now := time.Now().UTC()
	doc := Document{
		ID:          uuid.New(),
		Kind:        kind,
		Version:     maxVer + 1,
		Locale:      locale,
		Title:       title,
		BodyMD:      bodyMD,
		EffectiveAt: now,
		PublishedAt: now,
		PublishedBy: publishedBy,
	}
	m.docs[doc.ID] = doc
	return doc, nil
}

func (m *MemoryStore) ListLatestDocuments(_ context.Context, kind, locale string) ([]Document, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	latest := make(map[string]Document)
	for _, d := range m.docs {
		if kind != "" && d.Kind != kind {
			continue
		}
		if locale != "" && d.Locale != locale {
			continue
		}
		k := d.Kind + ":" + d.Locale
		if existing, ok := latest[k]; !ok || d.Version > existing.Version {
			latest[k] = d
		}
	}
	out := make([]Document, 0, len(latest))
	for _, d := range latest {
		out = append(out, d)
	}
	return out, nil
}

func (m *MemoryStore) GetDocumentByID(_ context.Context, id uuid.UUID) (Document, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.docs[id]
	if !ok {
		return Document{}, ErrNotFound
	}
	return d, nil
}

func (m *MemoryStore) RecordAcceptance(_ context.Context, userID, documentID uuid.UUID, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	doc, ok := m.docs[documentID]
	if !ok {
		return ErrNotFound
	}
	if m.records[userID] == nil {
		m.records[userID] = make(map[uuid.UUID]AcceptedRecord)
	}
	m.records[userID][documentID] = AcceptedRecord{
		DocumentID: documentID,
		Kind:       doc.Kind,
		Version:    doc.Version,
		Locale:     doc.Locale,
		AcceptedAt: time.Now().UTC(),
	}
	return nil
}

func (m *MemoryStore) ListActiveUserConsents(_ context.Context, userID uuid.UUID) ([]AcceptedRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]AcceptedRecord, 0, len(m.records[userID]))
	for _, r := range m.records[userID] {
		out = append(out, r)
	}
	return out, nil
}
