package mailer

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
	"sync"
)

// Mailer sends transactional emails without logging addresses or bodies.
type Mailer interface {
	Send(ctx context.Context, toEmail, subject, bodyText string) error
}

// SMTPAdapter delivers email over plain/STARTTLS SMTP (Mailpit in local dev).
type SMTPAdapter struct {
	host string
	port int
	from string
}

// NewSMTPAdapter creates an SMTPAdapter.
func NewSMTPAdapter(host string, port int, from string) *SMTPAdapter {
	return &SMTPAdapter{host: host, port: port, from: from}
}

// Send delivers an email via SMTP.
func (a *SMTPAdapter) Send(_ context.Context, toEmail, subject, bodyText string) error {
	if a.host == "" || a.port <= 0 || a.from == "" {
		return fmt.Errorf("smtp adapter not configured")
	}
	addr := fmt.Sprintf("%s:%d", a.host, a.port)
	cleanSubject := strings.ReplaceAll(strings.ReplaceAll(subject, "\r", ""), "\n", "")
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		a.from, toEmail, cleanSubject, bodyText)
	if err := smtp.SendMail(addr, nil, a.from, []string{toEmail}, []byte(msg)); err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}
	return nil
}

// SentEmail records an email in memory for tests.
type SentEmail struct {
	To      string
	Subject string
	Body    string
}

// FakeMailer stores sent emails in memory for tests.
type FakeMailer struct {
	mu     sync.Mutex
	Emails []SentEmail
	Err    error
}

// Send records the email in memory.
func (f *FakeMailer) Send(_ context.Context, toEmail, subject, bodyText string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Emails = append(f.Emails, SentEmail{To: toEmail, Subject: subject, Body: bodyText})
	return nil
}
