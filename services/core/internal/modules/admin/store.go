package admin

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/db/sqlcgen"
)

// ConfigEntry represents a versioned platform configuration item.
type ConfigEntry struct {
	Key       string
	Version   int32
	Value     map[string]any
	UpdatedBy uuid.UUID
	UpdatedAt time.Time
}

// AuditFilter filters audit_log queries.
type AuditFilter struct {
	ActorID string
	Entity  string
	Action  string
	Limit   int32
}

// Store abstracts persistence for platform configs and audit log queries.
type Store interface {
	ListConfigs(ctx context.Context) ([]ConfigEntry, error)
	UpsertConfig(ctx context.Context, key string, value map[string]any, reason string, updatedBy uuid.UUID) (ConfigEntry, error)
	QueryAuditLog(ctx context.Context, filter AuditFilter) ([]audit.Entry, error)
}

// PGStore implements Store using sqlcgen.Querier.
type PGStore struct {
	q sqlcgen.Querier
}

// NewPGStore creates a PostgreSQL-backed admin Store.
func NewPGStore(q sqlcgen.Querier) *PGStore {
	return &PGStore{q: q}
}

func (s *PGStore) ListConfigs(ctx context.Context) ([]ConfigEntry, error) {
	rows, err := s.q.ListPlatformConfigs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ConfigEntry, 0, len(rows))
	for _, r := range rows {
		var val map[string]any
		_ = json.Unmarshal(r.Value, &val)
		if val == nil {
			val = map[string]any{}
		}
		out = append(out, ConfigEntry{
			Key:       r.Key,
			Version:   r.Version,
			Value:     val,
			UpdatedBy: uuid.UUID(r.UpdatedBy.Bytes),
			UpdatedAt: r.UpdatedAt,
		})
	}
	return out, nil
}

func (s *PGStore) UpsertConfig(ctx context.Context, key string, value map[string]any, reason string, updatedBy uuid.UUID) (ConfigEntry, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return ConfigEntry{}, err
	}
	var pgUpdatedBy pgtype.UUID
	if updatedBy != uuid.Nil {
		pgUpdatedBy = pgtype.UUID{Bytes: updatedBy, Valid: true}
	}
	row, err := s.q.UpsertPlatformConfig(ctx, sqlcgen.UpsertPlatformConfigParams{
		Key:       key,
		Value:     raw,
		UpdatedBy: pgUpdatedBy,
	})
	if err != nil {
		return ConfigEntry{}, err
	}
	_ = s.q.InsertPlatformConfigHistory(ctx, sqlcgen.InsertPlatformConfigHistoryParams{
		Key:       row.Key,
		Version:   row.Version,
		Value:     row.Value,
		Reason:    reason,
		UpdatedBy: pgUpdatedBy,
	})
	return ConfigEntry{
		Key:       row.Key,
		Version:   row.Version,
		Value:     value,
		UpdatedBy: uuid.UUID(row.UpdatedBy.Bytes),
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func (s *PGStore) QueryAuditLog(ctx context.Context, filter AuditFilter) ([]audit.Entry, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.q.QueryAuditLog(ctx, sqlcgen.QueryAuditLogParams{
		Column1: filter.ActorID,
		Column2: filter.Entity,
		Column3: filter.Action,
		Limit:   limit,
	})
	if err != nil {
		return nil, err
	}
	out := make([]audit.Entry, 0, len(rows))
	for _, r := range rows {
		out = append(out, audit.Entry{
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
			At:        r.At,
		})
	}
	return out, nil
}

// MemoryStore implements Store in memory for unit tests.
type MemoryStore struct {
	mu      sync.Mutex
	configs map[string]ConfigEntry
	audits  []audit.Entry
}

// NewMemoryStore creates an in-memory admin Store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		configs: make(map[string]ConfigEntry),
	}
}

// SeedAuditEntries adds audit entries for unit tests.
func (m *MemoryStore) SeedAuditEntries(entries ...audit.Entry) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.audits = append(m.audits, entries...)
}

func (m *MemoryStore) ListConfigs(_ context.Context) ([]ConfigEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]ConfigEntry, 0, len(m.configs))
	for _, c := range m.configs {
		out = append(out, c)
	}
	return out, nil
}

func (m *MemoryStore) UpsertConfig(_ context.Context, key string, value map[string]any, _ string, updatedBy uuid.UUID) (ConfigEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ver := int32(1)
	if prev, ok := m.configs[key]; ok {
		ver = prev.Version + 1
	}
	entry := ConfigEntry{
		Key:       key,
		Version:   ver,
		Value:     value,
		UpdatedBy: updatedBy,
		UpdatedAt: time.Now().UTC(),
	}
	m.configs[key] = entry
	return entry, nil
}

func (m *MemoryStore) QueryAuditLog(_ context.Context, filter AuditFilter) ([]audit.Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	limit := int(filter.Limit)
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var out []audit.Entry
	for i := len(m.audits) - 1; i >= 0; i-- {
		e := m.audits[i]
		if filter.ActorID != "" && e.ActorID.String() != filter.ActorID {
			continue
		}
		if filter.Entity != "" && e.Entity != filter.Entity {
			continue
		}
		if filter.Action != "" && e.Action != filter.Action {
			continue
		}
		out = append(out, e)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}
