package push

import (
	"context"
	"sync"
)

// Sender delivers push notifications (FCM/APNs) without protected content.
type Sender interface {
	Send(ctx context.Context, userID, title, body string) error
}

// SentPush records a push notification in memory for tests.
type SentPush struct {
	UserID string
	Title  string
	Body   string
}

// FakeSender is an in-memory push Sender for tests and dev until FCM credentials are wired.
type FakeSender struct {
	mu       sync.Mutex
	Messages []SentPush
	Err      error
}

// Send records the push message.
func (f *FakeSender) Send(_ context.Context, userID, title, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Messages = append(f.Messages, SentPush{UserID: userID, Title: title, Body: body})
	return nil
}
