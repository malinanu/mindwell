package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

const GenesisHash = "GENESIS"

// Entry represents a single immutable row in audit_log.
type Entry struct {
	ID        int64
	ActorID   uuid.UUID
	ActorRole string
	Action    string
	Entity    string
	EntityID  string
	Reason    string
	IPHash    string
	PrevHash  string
	Hash      string
	At        time.Time
}

// Input is the caller-supplied payload to append an audit event.
type Input struct {
	ActorID   uuid.UUID
	ActorRole string
	Action    string
	Entity    string
	EntityID  string
	Reason    string
	IPHash    string
	At        time.Time
}

// Store abstracts persistence for the append-only audit log.
type Store interface {
	GetLatestHash(ctx context.Context) (string, bool, error)
	Insert(ctx context.Context, e Entry) (Entry, error)
	ListAsc(ctx context.Context, limit, offset int) ([]Entry, error)
}

// ComputeHash produces the deterministic SHA-256 link hash for an audit entry.
// Timestamps are truncated to microsecond precision to match PostgreSQL TIMESTAMPTZ.
func ComputeHash(prevHash string, e Entry) string {
	payload := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%s",
		prevHash,
		e.ActorID.String(),
		e.ActorRole,
		e.Action,
		e.Entity,
		e.EntityID,
		e.Reason,
		e.IPHash,
		e.At.UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano),
	)
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}

// Writer appends hash-chained entries to the audit log.
type Writer struct {
	mu    sync.Mutex
	store Store
}

// NewWriter creates an audit Writer.
func NewWriter(store Store) *Writer {
	return &Writer{store: store}
}

// Record appends a new hash-chained entry to the audit log.
func (w *Writer) Record(ctx context.Context, in Input) (Entry, error) {
	if in.ActorID == uuid.Nil {
		return Entry{}, errors.New("actor_id is required")
	}
	if in.Action == "" || in.Entity == "" {
		return Entry{}, errors.New("action and entity are required")
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	prevHash, ok, err := w.store.GetLatestHash(ctx)
	if err != nil {
		return Entry{}, fmt.Errorf("get latest audit hash: %w", err)
	}
	if !ok {
		prevHash = GenesisHash
	}

	at := in.At.UTC()
	if at.IsZero() {
		at = time.Now().UTC()
	}
	at = at.Truncate(time.Microsecond)

	entry := Entry{
		ActorID:   in.ActorID,
		ActorRole: in.ActorRole,
		Action:    in.Action,
		Entity:    in.Entity,
		EntityID:  in.EntityID,
		Reason:    in.Reason,
		IPHash:    in.IPHash,
		PrevHash:  prevHash,
		At:        at,
	}
	entry.Hash = ComputeHash(prevHash, entry)

	saved, err := w.store.Insert(ctx, entry)
	if err != nil {
		return Entry{}, fmt.Errorf("insert audit entry: %w", err)
	}
	return saved, nil
}

// BrokenChainError is returned when the audit log hash chain fails verification.
type BrokenChainError struct {
	EntryID int64
	Reason  string
}

func (e *BrokenChainError) Error() string {
	return fmt.Sprintf("audit chain broken at entry %d: %s", e.EntryID, e.Reason)
}

// Verifier walks the audit log and verifies every hash link.
type Verifier struct {
	store Store
}

// NewVerifier creates an audit chain Verifier.
func NewVerifier(store Store) *Verifier {
	return &Verifier{store: store}
}

// VerifyChain checks all entries in ascending order against the hash chain.
func (v *Verifier) VerifyChain(ctx context.Context) (int, error) {
	const pageSize = 500
	offset := 0
	expectedPrev := GenesisHash
	checked := 0

	for {
		rows, err := v.store.ListAsc(ctx, pageSize, offset)
		if err != nil {
			return checked, fmt.Errorf("list audit log: %w", err)
		}
		if len(rows) == 0 {
			break
		}
		for _, row := range rows {
			if row.PrevHash != expectedPrev {
				return checked, &BrokenChainError{
					EntryID: row.ID,
					Reason:  fmt.Sprintf("prev_hash mismatch: got %s want %s", row.PrevHash, expectedPrev),
				}
			}
			expectedHash := ComputeHash(expectedPrev, row)
			if row.Hash != expectedHash {
				return checked, &BrokenChainError{
					EntryID: row.ID,
					Reason:  "hash mismatch: row content was tampered",
				}
			}
			expectedPrev = row.Hash
			checked++
		}
		if len(rows) < pageSize {
			break
		}
		offset += len(rows)
	}
	return checked, nil
}

// MemoryStore is an in-memory audit Store for unit testing.
type MemoryStore struct {
	mu      sync.RWMutex
	entries []Entry
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{}
}

func (m *MemoryStore) GetLatestHash(_ context.Context) (string, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.entries) == 0 {
		return "", false, nil
	}
	return m.entries[len(m.entries)-1].Hash, true, nil
}

func (m *MemoryStore) Insert(_ context.Context, e Entry) (Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e.ID = int64(len(m.entries) + 1)
	m.entries = append(m.entries, e)
	return e, nil
}

func (m *MemoryStore) ListAsc(_ context.Context, limit, offset int) ([]Entry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if offset >= len(m.entries) {
		return nil, nil
	}
	end := offset + limit
	if end > len(m.entries) {
		end = len(m.entries)
	}
	out := make([]Entry, end-offset)
	copy(out, m.entries[offset:end])
	return out, nil
}
