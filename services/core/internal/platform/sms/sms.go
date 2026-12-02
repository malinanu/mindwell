package sms

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Sender delivers SMS messages without logging phone numbers or message bodies.
type Sender interface {
	Send(ctx context.Context, toPhone, message string) error
}

// TextLKConfig configures the Text.lk HTTP SMS gateway adapter.
type TextLKConfig struct {
	Endpoint string
	APIKey   string
	SenderID string
	Client   *http.Client
}

// TextLKAdapter sends SMS via the Text.lk API.
type TextLKAdapter struct {
	endpoint string
	apiKey   string
	senderID string
	client   *http.Client
}

// NewTextLKAdapter creates a Text.lk SMS adapter.
func NewTextLKAdapter(cfg TextLKConfig) *TextLKAdapter {
	ep := cfg.Endpoint
	if ep == "" {
		ep = "https://app.text.lk/api/v3/sms/send"
	}
	client := cfg.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &TextLKAdapter{
		endpoint: ep,
		apiKey:   cfg.APIKey,
		senderID: cfg.SenderID,
		client:   client,
	}
}

// Send dispatches an SMS through Text.lk.
func (a *TextLKAdapter) Send(ctx context.Context, toPhone, message string) error {
	if a.apiKey == "" {
		return fmt.Errorf("text.lk api key not configured")
	}
	payload := map[string]string{
		"recipient": toPhone,
		"sender_id": a.senderID,
		"type":      "plain",
		"message":   message,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal text.lk payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.endpoint, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("build text.lk request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+a.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		return fmt.Errorf("text.lk request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("text.lk returned status %d", resp.StatusCode)
	}
	return nil
}

// SentSMS records a dispatched SMS in memory for tests and local dev.
type SentSMS struct {
	ToPhone string
	Message string
}

// FakeSender is an in-memory Sender for unit and integration tests.
type FakeSender struct {
	mu       sync.Mutex
	Messages []SentSMS
	Err      error
}

// Send records the SMS in memory.
func (f *FakeSender) Send(_ context.Context, toPhone, message string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Messages = append(f.Messages, SentSMS{ToPhone: toPhone, Message: message})
	return nil
}

// Last returns the most recent SentSMS, if any.
func (f *FakeSender) Last() (SentSMS, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.Messages) == 0 {
		return SentSMS{}, false
	}
	return f.Messages[len(f.Messages)-1], true
}
