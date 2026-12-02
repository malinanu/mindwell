package kms_test

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func TestFileKEKProviderWrapUnwrapAndFileLoad(t *testing.T) {
	ctx := context.Background()
	hexKey := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	tmpDir := t.TempDir()
	keyPath := filepath.Join(tmpDir, "kek.key")
	if err := os.WriteFile(keyPath, []byte(hexKey+"\n"), 0o600); err != nil {
		t.Fatalf("write key file: %v", err)
	}

	p, err := kms.NewFileKEKProvider(keyPath)
	if err != nil {
		t.Fatalf("NewFileKEKProvider: %v", err)
	}
	if p.Name() != "file" {
		t.Fatalf("expected name file, got %s", p.Name())
	}

	dek := make([]byte, 32)
	for i := range dek {
		dek[i] = byte(i + 1)
	}
	wrapped, err := p.WrapDEK(ctx, dek)
	if err != nil {
		t.Fatalf("WrapDEK: %v", err)
	}
	unwrapped, err := p.UnwrapDEK(ctx, wrapped)
	if err != nil {
		t.Fatalf("UnwrapDEK: %v", err)
	}
	if !bytes.Equal(unwrapped, dek) {
		t.Fatal("unwrapped DEK mismatch")
	}

	// Tampered wrapped DEK fails
	tampered := append([]byte(nil), wrapped...)
	tampered[len(tampered)-1] ^= 0xFF
	if _, err := p.UnwrapDEK(ctx, tampered); err == nil {
		t.Fatal("expected error unwrapping tampered DEK")
	}

	// Short wrapped DEK fails
	if _, err := p.UnwrapDEK(ctx, []byte("short")); err == nil {
		t.Fatal("expected error unwrapping short DEK")
	}

	// Invalid DEK length fails
	if _, err := p.WrapDEK(ctx, []byte("too-short")); err == nil {
		t.Fatal("expected error wrapping non-32-byte DEK")
	}

	// Redaction check
	var logBuf bytes.Buffer
	slog.New(slog.NewJSONHandler(&logBuf, nil)).Info("kek", "provider", p)
	if strings.Contains(logBuf.String(), hexKey) || !strings.Contains(p.String(), "redacted") {
		t.Fatalf("KEK leaked or not redacted: %s", logBuf.String())
	}
}

func TestFileKEKProviderRawAndErrors(t *testing.T) {
	raw := make([]byte, 32)
	p, err := kms.NewFileKEKProviderFromBytes(raw)
	if err != nil {
		t.Fatalf("raw 32-byte key failed: %v", err)
	}
	if _, err := p.WrapDEK(context.Background(), raw); err != nil {
		t.Fatalf("WrapDEK with raw key failed: %v", err)
	}
	if _, err := kms.NewFileKEKProviderFromBytes([]byte("bad")); err == nil {
		t.Fatal("expected error for invalid key length")
	}
	if _, err := kms.NewFileKEKProvider(filepath.Join(t.TempDir(), "missing.key")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestOCIVaultKEKProvider(t *testing.T) {
	if _, err := kms.NewOCIVaultKEKProvider("  "); err == nil {
		t.Fatal("expected error for empty OCI key ID")
	}
	p, err := kms.NewOCIVaultKEKProvider("ocid1.key.oc1..example")
	if err != nil {
		t.Fatalf("NewOCIVaultKEKProvider: %v", err)
	}
	if p.Name() != "oci" {
		t.Fatalf("expected name oci, got %s", p.Name())
	}
	if _, err := p.WrapDEK(context.Background(), make([]byte, 32)); err == nil {
		t.Fatal("expected unconfigured error from local OCI stub")
	}
	if _, err := p.UnwrapDEK(context.Background(), make([]byte, 32)); err == nil {
		t.Fatal("expected unconfigured error from local OCI stub")
	}
}
