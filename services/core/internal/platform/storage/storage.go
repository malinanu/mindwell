package storage

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/mindwell-lk/mindwell/services/core/internal/platform/crypto"
)

const fileRecordClass = "files"

var ErrNotFound = errors.New("object not found")

// ObjectStore stores and retrieves API-encrypted files (R2/MinIO in production).
type ObjectStore interface {
	PutEncrypted(ctx context.Context, key string, plaintext []byte) error
	GetDecrypted(ctx context.Context, key string) ([]byte, error)
	PresignDownload(ctx context.Context, key string, ttl time.Duration) (string, error)
}

// MemoryObjectStore implements ObjectStore in memory with real AES-256-GCM envelope encryption.
type MemoryObjectStore struct {
	mu     sync.Mutex
	cipher *crypto.EnvelopeCipher
	blobs  map[string][]byte
}

// NewMemoryObjectStore creates an encrypted in-memory ObjectStore.
func NewMemoryObjectStore(cipher *crypto.EnvelopeCipher) *MemoryObjectStore {
	return &MemoryObjectStore{
		cipher: cipher,
		blobs:  make(map[string][]byte),
	}
}

func (m *MemoryObjectStore) PutEncrypted(ctx context.Context, key string, plaintext []byte) error {
	enc, err := m.cipher.Encrypt(ctx, fileRecordClass, plaintext)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.blobs[key] = enc
	return nil
}

func (m *MemoryObjectStore) GetDecrypted(ctx context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	enc, ok := m.blobs[key]
	m.mu.Unlock()
	if !ok {
		return nil, ErrNotFound
	}
	return m.cipher.Decrypt(ctx, fileRecordClass, enc)
}

func (m *MemoryObjectStore) PresignDownload(_ context.Context, key string, ttl time.Duration) (string, error) {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return fmt.Sprintf("https://storage.local/presigned/%s?expires=%d", key, time.Now().Add(ttl).Unix()), nil
}

// RawCiphertext returns stored encrypted bytes (for test verification that plaintext is never stored).
func (m *MemoryObjectStore) RawCiphertext(key string) ([]byte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.blobs[key]
	return b, ok
}
