package audit

import (
	"context"
	"errors"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db/sqlcgen"
)

// PGStore implements Store backed by PostgreSQL via sqlcgen.Queries.
type PGStore struct {
	q *sqlcgen.Queries
}

// NewPGStore creates a PostgreSQL-backed audit Store.
func NewPGStore(q *sqlcgen.Queries) *PGStore {
	return &PGStore{q: q}
}

func (s *PGStore) GetLatestHash(ctx context.Context) (string, bool, error) {
	row, err := s.q.GetLatestAuditHash(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}
	return row.Hash, true, nil
}

func (s *PGStore) Insert(ctx context.Context, e Entry) (Entry, error) {
	row, err := s.q.InsertAuditLog(ctx, sqlcgen.InsertAuditLogParams{
		ActorID:   e.ActorID,
		ActorRole: e.ActorRole,
		Action:    e.Action,
		Entity:    e.Entity,
		EntityID:  e.EntityID,
		Reason:    e.Reason,
		IpHash:    e.IPHash,
		PrevHash:  e.PrevHash,
		Hash:      e.Hash,
		At:        e.At.UTC(),
	})
	if err != nil {
		return Entry{}, err
	}
	return toEntry(row), nil
}

func clampInt32(v int) int32 {
	if v < 0 {
		return 0
	}
	if v > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(v) // #nosec G115 -- bounds checked above
}

func (s *PGStore) ListAsc(ctx context.Context, limit, offset int) ([]Entry, error) {
	rows, err := s.q.ListAuditLogAsc(ctx, sqlcgen.ListAuditLogAscParams{
		Limit:  clampInt32(limit),
		Offset: clampInt32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Entry, len(rows))
	for i, r := range rows {
		out[i] = toEntry(r)
	}
	return out, nil
}

func toEntry(r sqlcgen.AuditLog) Entry {
	return Entry{
		ID:        r.ID,
		ActorID:   r.ActorID,
		ActorRole: r.ActorRole,
		Action:    r.Action,
		Entity:    r.Entity,
		EntityID:  r.EntityID,
		Reason:    r.Reason,
		IPHash:    r.IpHash,
		PrevHash:  r.PrevHash,
		Hash:      r.Hash,
		At:        r.At.UTC(),
	}
}
