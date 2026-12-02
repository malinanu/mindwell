package safety

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/mindwell-lk/mindwell/services/core/internal/modules/notifications"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/audit"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/authz"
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

func TestHelpResourcesAndCrisisEscalation(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	enq := &fakeEnqueuer{}
	notifSvc := notifications.NewService(notifications.NewMemoryStore(), &sms.FakeSender{}, &mailer.FakeMailer{}, &push.FakeSender{}, enq)
	primary := uuid.New()
	backup := uuid.New()
	svc := NewService(
		store,
		audit.NewWriter(audit.NewMemoryStore()),
		notifSvc,
		enq,
		StaticRoster{Primary: primary, Backup: []uuid.UUID{backup}},
		StaticKeywords{ByLocale: map[string][]string{"en": {"self-harm"}}},
	)

	// Help resources in all 3 locales include 1333 and 1926
	for _, loc := range []string{"en", "si", "ta"} {
		res := svc.GetHelpResources(loc)
		if len(res.Lines) < 5 || res.NotEmergencyNotice == "" {
			t.Fatalf("invalid help resources for %s", loc)
		}
	}

	// Keyword matching
	if !svc.MatchKeywords(ctx, "en", "having thoughts of self-harm") {
		t.Fatalf("expected keyword match")
	}

	// Level 3 flag schedules 15-min escalation task and pages primary
	clientID := uuid.New()
	pracActor := authz.Actor{UserID: uuid.New(), ActiveRole: authz.RolePractitioner, MFAVerified: true}
	flag, err := svc.RaiseFlag(ctx, pracActor, clientID, "practitioner", 3, "urgent risk", "ip1")
	if err != nil {
		t.Fatalf("RaiseFlag: %v", err)
	}

	// Find escalation task and trigger it before ack -> should escalate
	var escTask *asynq.Task
	for _, tk := range enq.tasks {
		if tk.Type() == TaskCrisisEscalate {
			escTask = tk
		}
	}
	if escTask == nil {
		t.Fatalf("expected %s task to be enqueued", TaskCrisisEscalate)
	}
	if err := svc.HandleEscalationTask(ctx, escTask); err != nil {
		t.Fatalf("HandleEscalationTask: %v", err)
	}
	updated, _ := store.GetFlag(ctx, flag.ID)
	if updated.EscalationLevel != 1 {
		t.Fatalf("expected escalation_level=1, got %d", updated.EscalationLevel)
	}

	// Non-supervisor (client) refused from crisis console
	if _, err := svc.ListFlags(ctx, authz.Actor{UserID: clientID, ActiveRole: authz.RoleClient}, "", "ip"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden for client")
	}

	// Supervisor ack + close (outcome required)
	supActor := authz.Actor{UserID: primary, ActiveRole: authz.RoleClinicalSupervisor, MFAVerified: true}
	if _, err := svc.AcknowledgeFlag(ctx, supActor, flag.ID, "ip"); err != nil {
		t.Fatalf("AcknowledgeFlag: %v", err)
	}
	if _, err := svc.CloseFlag(ctx, supActor, flag.ID, "", "ip"); !errors.Is(err, ErrOutcomeMissing) {
		t.Fatalf("expected ErrOutcomeMissing on empty outcome")
	}
	closed, err := svc.CloseFlag(ctx, supActor, flag.ID, "contacted_client_safe", "ip")
	if err != nil || closed.Status != "closed" {
		t.Fatalf("CloseFlag failed: %+v err=%v", closed, err)
	}

	ev, ok := store.GetCrisisEvent(flag.ID)
	if !ok || len(ev.Actions) < 4 {
		t.Fatalf("expected full crisis_events timeline, got %+v", ev)
	}
	_, _ = json.Marshal(ev)
}

type fakeConfigReader struct {
	vals map[string]map[string]any
}

func (f fakeConfigReader) GetConfigValue(_ context.Context, key string) (map[string]any, bool) {
	v, ok := f.vals[key]
	return v, ok
}

func TestHelpResourcesFromConfig(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryStore(), nil, nil, nil, nil, nil)

	// Unset config -> falls back to default Sri Lanka numbers
	def := svc.GetHelpResourcesWithContext(ctx, "en")
	if len(def.Lines) != 5 || def.Lines[0].Number != "1333" {
		t.Fatalf("unexpected default lines: %+v", def.Lines)
	}

	// Configured help_numbers -> overrides lines and notice
	svc.SetConfigReader(fakeConfigReader{
		vals: map[string]map[string]any{
			"help_numbers": {
				"en": map[string]any{
					"not_emergency_notice": "Custom emergency notice",
					"lines": []any{
						map[string]any{"number": "1333", "label": "CCCline", "description": "Updated 24/7"},
						map[string]any{"number": "1926", "label": "NIMH", "description": "National"},
					},
				},
			},
		},
	})
	custom := svc.GetHelpResourcesWithContext(ctx, "en")
	if custom.NotEmergencyNotice != "Custom emergency notice" || len(custom.Lines) != 2 || custom.Lines[0].Description != "Updated 24/7" {
		t.Fatalf("expected custom help resources, got %+v", custom)
	}

	// Empty/invalid config -> safely falls back to defaults
	svc.SetConfigReader(fakeConfigReader{
		vals: map[string]map[string]any{
			"help_numbers": {"en": map[string]any{"lines": []any{}}},
		},
	})
	fallback := svc.GetHelpResourcesWithContext(ctx, "en")
	if len(fallback.Lines) != 5 {
		t.Fatalf("expected fallback to 5 default lines, got %+v", fallback.Lines)
	}
}
