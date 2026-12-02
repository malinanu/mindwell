package entitlements

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInsufficientCredits = errors.New("insufficient credits for requested practitioner tier")
	ErrInvalidInput        = errors.New("invalid credit input")
)

// LedgerEntry is an immutable append-only row in credit_ledger.
type LedgerEntry struct {
	ID        uuid.UUID
	OwnerKind string // "user" or "org_program"
	OwnerID   uuid.UUID
	Delta     int
	Source    string // "sponsored", "employer", "purchased"
	MaxTier   string // "associate", "senior", "consultant"
	Reason    string // "purchase", "subscription", "sponsorship", "booking", "refund", "expiry"
	RefID     string
	ExpiresAt *time.Time
	CreatedAt time.Time
}

// Balance summarizes available credits by tier and source.
type Balance struct {
	Total    int
	ByTier   map[string]int
	BySource map[string]int
}

// Service manages append-only session credits with per-owner concurrency locking.
type Service struct {
	mu      sync.Mutex
	entries []LedgerEntry
	nowFunc func() time.Time
}

// NewService constructs an entitlements Service.
func NewService() *Service {
	return &Service{
		nowFunc: func() time.Time { return time.Now().UTC() },
	}
}

// Grant appends a positive credit entry to the ledger.
func (s *Service) Grant(_ context.Context, ownerKind string, ownerID uuid.UUID, delta int, source, maxTier, reason, refID string, expiresAt *time.Time) (LedgerEntry, error) {
	if delta <= 0 || ownerID == uuid.Nil {
		return LedgerEntry{}, ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := LedgerEntry{
		ID:        uuid.New(),
		OwnerKind: ownerKind,
		OwnerID:   ownerID,
		Delta:     delta,
		Source:    source,
		MaxTier:   maxTier,
		Reason:    reason,
		RefID:     refID,
		ExpiresAt: expiresAt,
		CreatedAt: s.nowFunc(),
	}
	s.entries = append(s.entries, entry)
	return entry, nil
}

// SpendOne atomically spends 1 credit for requiredTier in order: sponsored -> employer -> purchased, then earliest expiry.
func (s *Service) SpendOne(_ context.Context, ownerKind string, ownerID uuid.UUID, requiredTier, reason, refID string) (LedgerEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.nowFunc()
	type bucket struct {
		source    string
		maxTier   string
		expiresAt *time.Time
		remaining int
	}
	buckets := make(map[string]*bucket)
	for _, e := range s.entries {
		if e.OwnerKind != ownerKind || e.OwnerID != ownerID {
			continue
		}
		if e.ExpiresAt != nil && !e.ExpiresAt.After(now) {
			continue
		}
		expKey := "none"
		if e.ExpiresAt != nil {
			expKey = e.ExpiresAt.UTC().Format(time.RFC3339)
		}
		k := e.Source + "|" + e.MaxTier + "|" + expKey
		b, ok := buckets[k]
		if !ok {
			b = &bucket{source: e.Source, maxTier: e.MaxTier, expiresAt: e.ExpiresAt}
			buckets[k] = b
		}
		b.remaining += e.Delta
	}

	var candidates []*bucket
	for _, b := range buckets {
		if b.remaining > 0 && tierCovers(b.maxTier, requiredTier) {
			candidates = append(candidates, b)
		}
	}
	if len(candidates) == 0 {
		return LedgerEntry{}, ErrInsufficientCredits
	}

	sort.Slice(candidates, func(i, j int) bool {
		pi, pj := sourcePriority(candidates[i].source), sourcePriority(candidates[j].source)
		if pi != pj {
			return pi < pj
		}
		ei, ej := candidates[i].expiresAt, candidates[j].expiresAt
		if ei != nil && ej != nil {
			return ei.Before(*ej)
		}
		if ei != nil {
			return true
		}
		return false
	})

	chosen := candidates[0]
	entry := LedgerEntry{
		ID:        uuid.New(),
		OwnerKind: ownerKind,
		OwnerID:   ownerID,
		Delta:     -1,
		Source:    chosen.source,
		MaxTier:   chosen.maxTier,
		Reason:    reason,
		RefID:     refID,
		ExpiresAt: chosen.expiresAt,
		CreatedAt: now,
	}
	s.entries = append(s.entries, entry)
	return entry, nil
}

// Refund returns 1 credit matching the original spent entry's source and maxTier.
func (s *Service) Refund(ctx context.Context, spentEntry LedgerEntry, refID string) (LedgerEntry, error) {
	return s.Grant(ctx, spentEntry.OwnerKind, spentEntry.OwnerID, 1, spentEntry.Source, spentEntry.MaxTier, "refund", refID, spentEntry.ExpiresAt)
}

// ExpireOverdue writes negative expiry entries for any unspent expired grants.
func (s *Service) ExpireOverdue(_ context.Context) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.nowFunc()
	type key struct {
		ownerKind string
		ownerID   uuid.UUID
		source    string
		maxTier   string
		exp       string
	}
	balances := make(map[key]int)
	expTimes := make(map[key]*time.Time)
	for _, e := range s.entries {
		if e.ExpiresAt == nil || e.ExpiresAt.After(now) {
			continue
		}
		k := key{e.OwnerKind, e.OwnerID, e.Source, e.MaxTier, e.ExpiresAt.UTC().Format(time.RFC3339)}
		balances[k] += e.Delta
		expTimes[k] = e.ExpiresAt
	}
	count := 0
	for k, rem := range balances {
		if rem > 0 {
			s.entries = append(s.entries, LedgerEntry{
				ID:        uuid.New(),
				OwnerKind: k.ownerKind,
				OwnerID:   k.ownerID,
				Delta:     -rem,
				Source:    k.source,
				MaxTier:   k.maxTier,
				Reason:    "expiry",
				ExpiresAt: expTimes[k],
				CreatedAt: now,
			})
			count++
		}
	}
	return count
}

// GetBalance computes the current non-expired balance from the ledger.
func (s *Service) GetBalance(_ context.Context, ownerKind string, ownerID uuid.UUID) Balance {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.nowFunc()
	bal := Balance{
		ByTier:   map[string]int{},
		BySource: map[string]int{},
	}
	for _, e := range s.entries {
		if e.OwnerKind != ownerKind || e.OwnerID != ownerID {
			continue
		}
		if e.ExpiresAt != nil && !e.ExpiresAt.After(now) {
			continue
		}
		bal.Total += e.Delta
		bal.ByTier[e.MaxTier] += e.Delta
		bal.BySource[e.Source] += e.Delta
	}
	return bal
}

// ListLedger returns all ledger entries for an owner.
func (s *Service) ListLedger(_ context.Context, ownerKind string, ownerID uuid.UUID) []LedgerEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []LedgerEntry
	for _, e := range s.entries {
		if e.OwnerKind == ownerKind && e.OwnerID == ownerID {
			out = append(out, e)
		}
	}
	return out
}

func sourcePriority(source string) int {
	switch source {
	case "sponsored":
		return 1
	case "employer":
		return 2
	default:
		return 3
	}
}

func tierRank(tier string) int {
	switch tier {
	case "associate":
		return 1
	case "senior":
		return 2
	case "consultant":
		return 3
	default:
		return 0
	}
}

func tierCovers(creditMaxTier, requiredTier string) bool {
	return tierRank(creditMaxTier) >= tierRank(requiredTier)
}
