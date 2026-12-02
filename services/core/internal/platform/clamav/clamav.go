package clamav

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

var ErrInfected = errors.New("file failed antivirus scan")

// Scanner scans uploaded bytes for malware before storage.
type Scanner interface {
	Scan(ctx context.Context, data []byte) error
}

// ClamdScanner connects to clamd via TCP INSTREAM.
type ClamdScanner struct {
	addr string
}

// NewClamdScanner creates a ClamdScanner.
func NewClamdScanner(addr string) *ClamdScanner {
	return &ClamdScanner{addr: addr}
}

// Scan streams data to clamd and rejects infected files.
func (s *ClamdScanner) Scan(ctx context.Context, data []byte) error {
	if s.addr == "" {
		return fmt.Errorf("clamav address not configured")
	}
	dialer := net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", s.addr)
	if err != nil {
		return fmt.Errorf("clamav connect: %w", err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))

	if _, err := conn.Write([]byte("zINSTREAM\x00")); err != nil {
		return err
	}
	const chunkSize = 8192
	for offset := 0; offset < len(data); offset += chunkSize {
		end := offset + chunkSize
		if end > len(data) {
			end = len(data)
		}
		chunk := data[offset:end]
		var lenBuf [4]byte
		binary.BigEndian.PutUint32(lenBuf[:], uint32(len(chunk))) //nolint:gosec // chunk <= 8192
		if _, err := conn.Write(lenBuf[:]); err != nil {
			return err
		}
		if _, err := conn.Write(chunk); err != nil {
			return err
		}
	}
	var zero [4]byte
	if _, err := conn.Write(zero[:]); err != nil {
		return err
	}

	resp, err := io.ReadAll(io.LimitReader(conn, 1024))
	if err != nil {
		return err
	}
	text := string(bytes.TrimRight(resp, "\x00\r\n "))
	if strings.HasSuffix(text, "FOUND") {
		return ErrInfected
	}
	if !strings.HasSuffix(text, "OK") {
		return fmt.Errorf("unexpected clamav response: %s", text)
	}
	return nil
}

// FakeScanner is a deterministic Scanner for unit tests.
type FakeScanner struct {
	RejectEICAR bool
	ForceErr    error
}

// Scan rejects EICAR test signatures when RejectEICAR is true.
func (f *FakeScanner) Scan(_ context.Context, data []byte) error {
	if f.ForceErr != nil {
		return f.ForceErr
	}
	if f.RejectEICAR && bytes.Contains(data, []byte("EICAR-STANDARD-ANTIVIRUS-TEST-FILE")) {
		return ErrInfected
	}
	return nil
}
