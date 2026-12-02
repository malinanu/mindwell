package kms

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// KEKProvider wraps and unwraps Data Encryption Keys (DEKs) using a Key Encryption Key (KEK).
type KEKProvider interface {
	WrapDEK(ctx context.Context, plaintextDEK []byte) ([]byte, error)
	UnwrapDEK(ctx context.Context, wrappedDEK []byte) ([]byte, error)
	Name() string
}

// FileKEKProvider is a local-dev KEKProvider backed by a 32-byte AES-256 key file.
type FileKEKProvider struct {
	key []byte
}

// NewFileKEKProvider loads a 32-byte raw or 64-char hex key from path.
func NewFileKEKProvider(path string) (*FileKEKProvider, error) {
	raw, err := os.ReadFile(filepath.Clean(path)) // #nosec G304 -- path is configured by operator
	if err != nil {
		return nil, fmt.Errorf("read kek file: %w", err)
	}
	return NewFileKEKProviderFromBytes(raw)
}

// NewFileKEKProviderFromBytes constructs a FileKEKProvider from raw 32-byte or 64-char hex bytes.
func NewFileKEKProviderFromBytes(raw []byte) (*FileKEKProvider, error) {
	trimmed := strings.TrimSpace(string(raw))
	if len(trimmed) == 64 {
		decoded, err := hex.DecodeString(trimmed)
		if err == nil && len(decoded) == 32 {
			return &FileKEKProvider{key: decoded}, nil
		}
	}
	if len(raw) == 32 {
		cp := make([]byte, 32)
		copy(cp, raw)
		return &FileKEKProvider{key: cp}, nil
	}
	return nil, errors.New("kek must be 32 raw bytes or 64 hex characters")
}

// String redacts the key material.
func (p *FileKEKProvider) String() string { return "FileKEKProvider{redacted}" }

// LogValue redacts the key material for slog.
func (p *FileKEKProvider) LogValue() slog.Value {
	return slog.StringValue("FileKEKProvider{redacted}")
}

func (p *FileKEKProvider) Name() string { return "file" }

func (p *FileKEKProvider) WrapDEK(_ context.Context, plaintextDEK []byte) ([]byte, error) {
	if len(plaintextDEK) != 32 {
		return nil, errors.New("dek must be 32 bytes")
	}
	block, err := aes.NewCipher(p.key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintextDEK, nil), nil
}

func (p *FileKEKProvider) UnwrapDEK(_ context.Context, wrappedDEK []byte) ([]byte, error) {
	block, err := aes.NewCipher(p.key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(wrappedDEK) < ns+gcm.Overhead() {
		return nil, errors.New("wrapped dek too short")
	}
	nonce, ct := wrappedDEK[:ns], wrappedDEK[ns:]
	return gcm.Open(nil, nonce, ct, nil)
}

// OCIVaultKEKProvider wraps/unwraps DEKs via Oracle Cloud Infrastructure Vault.
type OCIVaultKEKProvider struct {
	keyID string
}

// NewOCIVaultKEKProvider creates an OCI Vault KEK provider for the given key OCID.
func NewOCIVaultKEKProvider(keyID string) (*OCIVaultKEKProvider, error) {
	if strings.TrimSpace(keyID) == "" {
		return nil, errors.New("oci vault key id is required")
	}
	return &OCIVaultKEKProvider{keyID: keyID}, nil
}

func (p *OCIVaultKEKProvider) Name() string { return "oci" }

func (p *OCIVaultKEKProvider) WrapDEK(_ context.Context, _ []byte) ([]byte, error) {
	return nil, errors.New("oci vault kms client not configured in local build")
}

func (p *OCIVaultKEKProvider) UnwrapDEK(_ context.Context, _ []byte) ([]byte, error) {
	return nil, errors.New("oci vault kms client not configured in local build")
}
