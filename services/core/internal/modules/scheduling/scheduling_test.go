package scheduling

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/entitlements"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

func TestSlotGenerationBookingConcurrencyAndCancelPolicy(t *testing.T) {
	ctx := context.Background()
	credits := entitlements.NewService()
	svc := NewService(credits, nil, nil)

	client1 := uuid.New()
	client2 := uuid.New()
	pracID := uuid.New()

	_, _ = credits.Grant(ctx, "user", client1, 1, "purchased", "associate", "purchase", "o1", nil)
	_, _ = credits.Grant(ctx, "user", client2, 1, "purchased", "associate", "purchase", "o2", nil)

	start := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Hour)
	end := start.Add(50 * time.Minute)

	// Two clients race for the same slot -> 1 succeeds, 1 gets ErrSlotConflict and keeps credit
	var okCount atomic.Int32
	var wg sync.WaitGroup
	for _, cid := range []uuid.UUID{client1, client2} {
		wg.Add(1)
		go func(c uuid.UUID) {
			defer wg.Done()
			if _, err := svc.Book(ctx, c, pracID, start, end, "video", uuid.NewString()); err == nil {
				okCount.Add(1)
			}
		}(cid)
	}
	wg.Wait()
	if okCount.Load() != 1 {
		t.Fatalf("expected 1 booking to succeed, got %d", okCount.Load())
	}
	if credits.GetBalance(ctx, "user", client1).Total+credits.GetBalance(ctx, "user", client2).Total != 1 {
		t.Fatalf("expected 1 total remaining credit across both clients")
	}

	// Cancel >24h before start refunds the credit
	appts := svc.ListForUser(ctx, pracID)
	if len(appts) != 1 {
		t.Fatalf("expected 1 appointment")
	}
	if _, err := svc.Cancel(ctx, authz.Actor{UserID: appts[0].ClientID, ActiveRole: authz.RoleClient}, appts[0].ID, "reschedule"); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if credits.GetBalance(ctx, "user", appts[0].ClientID).Total != 1 {
		t.Fatalf("expected credit refunded on >24h cancel")
	}

	// Booking inside 12h notice refused
	tooSoon := time.Now().UTC().Add(2 * time.Hour)
	if _, err := svc.Book(ctx, client1, pracID, tooSoon, tooSoon.Add(50*time.Minute), "video", "soon"); !errors.Is(err, ErrInvalidSlot) {
		t.Fatalf("expected ErrInvalidSlot inside 12h notice, got %v", err)
	}
}
