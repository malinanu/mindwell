package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/mailer"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/push"
	"github.com/mindwell-lk/mindwell/services/core/internal/platform/sms"
)

const (
	TaskSendNotification = "notifications:send"
	PriorityNormal       = "normal"
	PriorityCrisis       = "crisis"
	PrioritySecurity     = "security"
)

var colomboLoc = loadColomboLocation()

func loadColomboLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Colombo")
	if err != nil {
		return time.FixedZone("Asia/Colombo", 5*3600+30*60)
	}
	return loc
}

// TaskPayload is the asynq payload (never contains protected health data).
type TaskPayload struct {
	NotificationID uuid.UUID `json:"notification_id"`
	UserID         uuid.UUID `json:"user_id"`
	Channel        string    `json:"channel"`
	Template       string    `json:"template"`
	Locale         string    `json:"locale"`
	Priority       string    `json:"priority"`
	ToAddress      string    `json:"to_address,omitempty"`
}

// Service manages notification queueing, quiet hours, delivery, and preferences.
type Service struct {
	store   Store
	sms     sms.Sender
	mailer  mailer.Mailer
	push    push.Sender
	enq     TaskEnqueuer
	nowFunc func() time.Time
}

// TaskEnqueuer abstracts asynq.Client for testing.
type TaskEnqueuer interface {
	Enqueue(task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error)
}

// NewService creates a notifications Service.
func NewService(store Store, smsSender sms.Sender, mailSender mailer.Mailer, pushSender push.Sender, enq TaskEnqueuer) *Service {
	return &Service{
		store:   store,
		sms:     smsSender,
		mailer:  mailSender,
		push:    pushSender,
		enq:     enq,
		nowFunc: func() time.Time { return time.Now().UTC() },
	}
}

// Queue dispatches or defers a notification according to user preferences and quiet hours (22:00-07:00).
func (s *Service) Queue(ctx context.Context, userID uuid.UUID, channel, templateID, locale, priority, toAddress string) (Record, error) {
	if _, err := RenderTemplate(templateID, locale); err != nil {
		return Record{}, err
	}
	if priority == "" {
		priority = PriorityNormal
	}
	prefs, err := s.store.GetPreferences(ctx, userID)
	if err != nil {
		return Record{}, err
	}

	// Crisis and security alerts cannot be switched off.
	if priority == PriorityNormal && !isChannelEnabled(prefs, channel) {
		return Record{}, nil
	}

	now := s.nowFunc()
	scheduledAt := now
	status := "queued"
	if priority == PriorityNormal && prefs.QuietHoursEnabled {
		if nextWindow, inQuiet := NextAllowedTime(now); inQuiet {
			scheduledAt = nextWindow
			status = "deferred"
		}
	}

	rec, err := s.store.CreateNotification(ctx, Record{
		UserID:      userID,
		Channel:     channel,
		Template:    templateID,
		Locale:      locale,
		Priority:    priority,
		Status:      status,
		ScheduledAt: scheduledAt,
	})
	if err != nil {
		return Record{}, err
	}

	payloadBytes, err := json.Marshal(TaskPayload{
		NotificationID: rec.ID,
		UserID:         userID,
		Channel:        channel,
		Template:       templateID,
		Locale:         locale,
		Priority:       priority,
		ToAddress:      toAddress,
	})
	if err != nil {
		return Record{}, err
	}

	if s.enq != nil {
		queueName := "default"
		if priority == PriorityCrisis {
			queueName = "critical"
		}
		opts := []asynq.Option{asynq.Queue(queueName)}
		if scheduledAt.After(now) {
			opts = append(opts, asynq.ProcessAt(scheduledAt))
		}
		if _, err := s.enq.Enqueue(asynq.NewTask(TaskSendNotification, payloadBytes), opts...); err != nil {
			return Record{}, err
		}
	}
	return rec, nil
}

// HandleTask executes a queued notification task in the worker binary.
func (s *Service) HandleTask(ctx context.Context, t *asynq.Task) error {
	var p TaskPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	tpl, err := RenderTemplate(p.Template, p.Locale)
	if err != nil {
		return err
	}

	var sendErr error
	switch p.Channel {
	case "sms":
		if s.sms != nil && p.ToAddress != "" {
			sendErr = s.sms.Send(ctx, p.ToAddress, tpl.Body)
		}
	case "email":
		if s.mailer != nil && p.ToAddress != "" {
			sendErr = s.mailer.Send(ctx, p.ToAddress, tpl.Subject, tpl.Body)
		}
	case "push":
		if s.push != nil {
			sendErr = s.push.Send(ctx, p.UserID.String(), tpl.Subject, tpl.Body)
		}
	default:
		return fmt.Errorf("unsupported channel %q", p.Channel)
	}

	if sendErr != nil {
		_ = s.store.UpdateNotificationStatus(ctx, p.NotificationID, "failed", nil)
		return sendErr
	}
	now := s.nowFunc()
	return s.store.UpdateNotificationStatus(ctx, p.NotificationID, "sent", &now)
}

// GetPreferences returns the user's notification preferences.
func (s *Service) GetPreferences(ctx context.Context, userID uuid.UUID) (Preferences, error) {
	return s.store.GetPreferences(ctx, userID)
}

// UpdatePreferences updates the user's notification preferences.
func (s *Service) UpdatePreferences(ctx context.Context, prefs Preferences) (Preferences, error) {
	return s.store.UpsertPreferences(ctx, prefs)
}

// NextAllowedTime returns 07:00 Asia/Colombo if now falls in quiet hours (22:00-07:00).
func NextAllowedTime(now time.Time) (time.Time, bool) {
	local := now.In(colomboLoc)
	hour := local.Hour()
	if hour >= 22 {
		next := time.Date(local.Year(), local.Month(), local.Day()+1, 7, 0, 0, 0, colomboLoc)
		return next.UTC(), true
	}
	if hour < 7 {
		next := time.Date(local.Year(), local.Month(), local.Day(), 7, 0, 0, 0, colomboLoc)
		return next.UTC(), true
	}
	return now, false
}

func isChannelEnabled(p Preferences, channel string) bool {
	switch channel {
	case "sms":
		return p.SMSEnabled
	case "email":
		return p.EmailEnabled
	case "push":
		return p.PushEnabled
	default:
		return false
	}
}
