package video

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/scheduling"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
)

func TestJoinWindowAndWebhookAttendance(t *testing.T) {
	ctx := context.Background()
	sched := scheduling.NewService(nil, nil, nil)
	clientID := uuid.New()
	pracID := uuid.New()
	apptStart := time.Now().UTC().Add(24 * time.Hour)
	appt, err := sched.Book(ctx, clientID, pracID, apptStart, apptStart.Add(50*time.Minute), "video", "v1")
	if err != nil {
		t.Fatalf("Book: %v", err)
	}

	svc := NewService(sched, "wss://rtc.mindwell.lk", "key", "secret")

	// Outside window refused
	if _, err := svc.Join(ctx, authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}, appt.ID); !errors.Is(err, ErrOutsideWindow) {
		t.Fatalf("expected ErrOutsideWindow, got %v", err)
	}

	// Inside window succeeds
	svc.nowFunc = func() time.Time { return apptStart.Add(-5 * time.Minute) }
	res, err := svc.Join(ctx, authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}, appt.ID)
	if err != nil || res.Token == "" {
		t.Fatalf("Join failed: %v", err)
	}
	svc.HandleWebhook(ctx, "participant_joined", res.RoomName, clientID.String())
	if !svc.JoinedAppointments()[appt.ID] {
		t.Fatalf("expected appointment marked joined")
	}
}
