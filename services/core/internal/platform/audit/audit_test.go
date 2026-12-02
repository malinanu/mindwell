package audit

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAuditWriterAndVerifier(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	w := NewWriter(store)
	v := NewVerifier(store)

	actor := uuid.New()
	for i := 0; i < 5; i++ {
		_, err := w.Record(ctx, Input{
			ActorID:   actor,
			ActorRole: "practitioner",
			Action:    "notes.read",
			Entity:    "clinical_note",
			EntityID:  uuid.NewString(),
			Reason:    "session_prep",
		})
		if err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
	}

	checked, err := v.VerifyChain(ctx)
	if err != nil {
		t.Fatalf("verify chain: %v", err)
	}
	if checked != 5 {
		t.Fatalf("expected 5 checked entries, got %d", checked)
	}

	// Tamper with row #3 (index 2)
	store.mu.Lock()
	store.entries[2].Action = "notes.delete"
	store.mu.Unlock()

	_, err = v.VerifyChain(ctx)
	if err == nil {
		t.Fatal("expected broken chain error after tampering row 3")
	}
	var broken *BrokenChainError
	if !errors.As(err, &broken) {
		t.Fatalf("expected BrokenChainError, got %T: %v", err, err)
	}
	if broken.EntryID != 3 {
		t.Fatalf("expected break reported at entry 3, got %d", broken.EntryID)
	}
}

func TestAuditMicrosecondTruncationAndValidation(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	w := NewWriter(store)
	v := NewVerifier(store)

	if _, err := w.Record(ctx, Input{Action: "x", Entity: "y"}); err == nil {
		t.Fatal("expected error for nil ActorID")
	}
	if _, err := w.Record(ctx, Input{ActorID: uuid.New()}); err == nil {
		t.Fatal("expected error for missing action/entity")
	}

	// Supply timestamp with sub-microsecond nanoseconds (e.g. .123456789)
	nsTime := time.Date(2026, 12, 2, 10, 0, 0, 123456789, time.UTC)
	saved, err := w.Record(ctx, Input{
		ActorID:   uuid.New(),
		ActorRole: "super_admin",
		Action:    "break_glass",
		Entity:    "clinical_note",
		EntityID:  "n-1",
		Reason:    "emergency",
		At:        nsTime,
	})
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	if saved.At.Nanosecond()%1000 != 0 {
		t.Fatalf("expected microsecond-truncated timestamp, got %v", saved.At)
	}

	// Simulate PostgreSQL TIMESTAMPTZ returning microsecond-precision timestamp
	store.mu.Lock()
	store.entries[0].At = store.entries[0].At.Truncate(time.Microsecond)
	store.mu.Unlock()

	checked, err := v.VerifyChain(ctx)
	if err != nil || checked != 1 {
		t.Fatalf("expected clean verification after microsecond truncation, got checked=%d err=%v", checked, err)
	}

	// PrevHash tampering check
	store.mu.Lock()
	store.entries[0].PrevHash = "BAD_PREV"
	store.mu.Unlock()
	if _, err := v.VerifyChain(ctx); err == nil {
		t.Fatal("expected BrokenChainError on prev_hash mismatch")
	}
}
