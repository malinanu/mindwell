package entitlements

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCreditSpendOrderAndConcurrency(t *testing.T) {
	ctx := context.Background()
	svc := NewService()
	userID := uuid.New()

	later := time.Now().UTC().Add(30 * 24 * time.Hour)
	sooner := time.Now().UTC().Add(7 * 24 * time.Hour)

	_, _ = svc.Grant(ctx, "user", userID, 1, "purchased", "consultant", "purchase", "ord-1", &later)
	_, _ = svc.Grant(ctx, "user", userID, 1, "employer", "senior", "sponsorship", "org-1", &later)
	_, _ = svc.Grant(ctx, "user", userID, 1, "sponsored", "associate", "sponsorship", "ngo-1", &sooner)

	// Should spend sponsored first for associate
	e1, err := svc.SpendOne(ctx, "user", userID, "associate", "booking", "b1")
	if err != nil || e1.Source != "sponsored" {
		t.Fatalf("expected sponsored first, got %+v err=%v", e1, err)
	}
	// Next should spend employer for senior
	e2, err := svc.SpendOne(ctx, "user", userID, "senior", "booking", "b2")
	if err != nil || e2.Source != "employer" {
		t.Fatalf("expected employer second, got %+v err=%v", e2, err)
	}

	// Concurrency test: 20 parallel bookings on remaining 1 credit -> exactly 1 succeeds
	var okCount atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.SpendOne(ctx, "user", userID, "consultant", "booking", "race"); err == nil {
				okCount.Add(1)
			}
		}()
	}
	wg.Wait()
	if okCount.Load() != 1 {
		t.Fatalf("expected exactly 1 concurrent spend to succeed, got %d", okCount.Load())
	}
}
