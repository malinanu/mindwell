package notifications

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/mailer"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/push"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/sms"
)

type fakeEnqueuer struct {
	tasks []*asynq.Task
}

func (f *fakeEnqueuer) Enqueue(task *asynq.Task, _ ...asynq.Option) (*asynq.TaskInfo, error) {
	f.tasks = append(f.tasks, task)
	return &asynq.TaskInfo{ID: uuid.NewString()}, nil
}

func TestTemplatesHaveNoProtectedFields(t *testing.T) {
	if err := ValidateTemplates(); err != nil {
		t.Fatalf("ValidateTemplates failed: %v", err)
	}
	for _, loc := range []string{"en", "si", "ta"} {
		tpl, err := RenderTemplate("account_update", loc)
		if err != nil || tpl.Subject == "" || tpl.Body == "" {
			t.Fatalf("RenderTemplate(%s) invalid: %+v, err=%v", loc, tpl, err)
		}
	}
}

func TestQuietHoursAndCrisisBypass(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	enq := &fakeEnqueuer{}
	smsSender := &sms.FakeSender{}
	mailSender := &mailer.FakeMailer{}
	pushSender := &push.FakeSender{}
	svc := NewService(store, smsSender, mailSender, pushSender, enq)

	// 23:30 Asia/Colombo is inside quiet hours (22:00-07:00)
	colombo2330 := time.Date(2026, 12, 2, 23, 30, 0, 0, colomboLoc).UTC()
	svc.nowFunc = func() time.Time { return colombo2330 }

	userID := uuid.New()
	recNormal, err := svc.Queue(ctx, userID, "email", "account_update", "en", PriorityNormal, "user@example.com")
	if err != nil {
		t.Fatalf("Queue normal: %v", err)
	}
	if recNormal.Status != "deferred" {
		t.Fatalf("expected deferred during quiet hours, got %s", recNormal.Status)
	}
	if recNormal.ScheduledAt.In(colomboLoc).Hour() != 7 {
		t.Fatalf("expected scheduled at 07:00 Asia/Colombo, got %v", recNormal.ScheduledAt.In(colomboLoc))
	}

	// Crisis paging bypasses quiet hours and channel opt-out
	_, _ = svc.UpdatePreferences(ctx, Preferences{UserID: userID, SMSEnabled: false, EmailEnabled: false, PushEnabled: false, QuietHoursEnabled: true})
	recCrisis, err := svc.Queue(ctx, userID, "sms", "crisis_page", "si", PriorityCrisis, "+94771234567")
	if err != nil {
		t.Fatalf("Queue crisis: %v", err)
	}
	if recCrisis.Status != "queued" {
		t.Fatalf("expected crisis to bypass quiet hours, got %s", recCrisis.Status)
	}

	// Execute queued task via HandleTask
	if len(enq.tasks) != 2 {
		t.Fatalf("expected 2 enqueued tasks, got %d", len(enq.tasks))
	}
	if err := svc.HandleTask(ctx, enq.tasks[1]); err != nil {
		t.Fatalf("HandleTask crisis: %v", err)
	}
	if len(smsSender.Messages) != 1 {
		t.Fatalf("expected 1 sent SMS, got %d", len(smsSender.Messages))
	}
	var payload TaskPayload
	_ = json.Unmarshal(enq.tasks[0].Payload(), &payload)
	if payload.Template != "account_update" {
		t.Fatalf("unexpected payload template: %s", payload.Template)
	}
}
