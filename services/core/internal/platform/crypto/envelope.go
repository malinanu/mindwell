package crypto

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

const (
	magicHeader = "MW1:"
	nonceSize   = 12
	dekSize     = 32
	// MaxDEKCacheTTL caps unwrapped DEK caching in API memory at 10 minutes per spec.
	MaxDEKCacheTTL = 10 * time.Minute
)

// WrappedDEKStore persists wrapped DEKs keyed by (recordClass, keyVersion).
type WrappedDEKStore interface {
	GetWrappedDEK(ctx context.Context, recordClass string, version uint32) ([]byte, bool, error)
	SaveWrappedDEK(ctx context.Context, recordClass string, version uint32, wrapped []byte) error
}

// MemoryDEKStore is an in-memory WrappedDEKStore for tests and local dev.
type MemoryDEKStore struct {
	mu   sync.RWMutex
	deks map[string][]byte
}

func NewMemoryDEKStore() *MemoryDEKStore {
	return &MemoryDEKStore{deks: make(map[string][]byte)}
}

func dekKey(class string, version uint32) string {
	return fmt.Sprintf("%s:%d", class, version)
}

func (s *MemoryDEKStore) GetWrappedDEK(_ context.Context, class string, version uint32) ([]byte, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.deks[dekKey(class, version)]
	if !ok {
		return nil, false, nil
	}
	cp := make([]byte, len(v))
	copy(cp, v)
	return cp, true, nil
}

func (s *MemoryDEKStore) SaveWrappedDEK(_ context.Context, class string, version uint32, wrapped []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make([]byte, len(wrapped))
	copy(cp, wrapped)
	s.deks[dekKey(class, version)] = cp
	return nil
}

type cachedDEK struct {
	key       []byte
	expiresAt time.Time
}

// EnvelopeCipher performs AES-256-GCM envelope encryption with versioned DEKs and bounded caching.
type EnvelopeCipher struct {
	kek            kms.KEKProvider
	store          WrappedDEKStore
	cacheTTL       time.Duration
	now            func() time.Time
	dekCreateMu    sync.Mutex
	mu             sync.RWMutex
	currentVersion uint32
	cache          map[string]cachedDEK
}

// NewEnvelopeCipher creates an EnvelopeCipher with the given KEKProvider and WrappedDEKStore.
func NewEnvelopeCipher(kek kms.KEKProvider, store WrappedDEKStore, cacheTTL time.Duration) (*EnvelopeCipher, error) {
	if kek == nil {
		return nil, errors.New("kek provider is required")
	}
	if store == nil {
		return nil, errors.New("wrapped dek store is required")
	}
	if cacheTTL <= 0 || cacheTTL > MaxDEKCacheTTL {
		cacheTTL = MaxDEKCacheTTL
	}
	return &EnvelopeCipher{
		kek:            kek,
		store:          store,
		cacheTTL:       cacheTTL,
		now:            time.Now,
		currentVersion: 1,
		cache:          make(map[string]cachedDEK),
	}, nil
}

// LogValue ensures key material is never logged.
func (c *EnvelopeCipher) LogValue() slog.Value {
	c.mu.RLock()
	v := c.currentVersion
	c.mu.RUnlock()
	return slog.GroupValue(
		slog.String("kek_provider", c.kek.Name()),
		slog.Uint64("current_version", uint64(v)),
	)
}

// CurrentVersion returns the active key version used for new encryptions.
func (c *EnvelopeCipher) CurrentVersion() uint32 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.currentVersion
}

// RotateKey advances the active key version for subsequent Encrypt calls.
func (c *EnvelopeCipher) RotateKey(newVersion uint32) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if newVersion <= c.currentVersion {
		return fmt.Errorf("new version %d must be greater than current version %d", newVersion, c.currentVersion)
	}
	c.currentVersion = newVersion
	return nil
}

// Encrypt encrypts plaintext under the active DEK for recordClass.
func (c *EnvelopeCipher) Encrypt(ctx context.Context, recordClass string, plaintext []byte) ([]byte, error) {
	if recordClass == "" {
		return nil, errors.New("recordClass is required")
	}
	ver := c.CurrentVersion()
	dek, err := c.getOrCreateDEK(ctx, recordClass, ver)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(dek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	aad := aadFor(recordClass, ver)
	sealed := gcm.Seal(nil, nonce, plaintext, aad)

	out := make([]byte, 0, len(magicHeader)+4+nonceSize+len(sealed))
	out = append(out, magicHeader...)
	var verBuf [4]byte
	binary.BigEndian.PutUint32(verBuf[:], ver)
	out = append(out, verBuf[:]...)
	out = append(out, nonce...)
	out = append(out, sealed...)
	return out, nil
}

// Decrypt authenticates and decrypts ciphertext produced by Encrypt for recordClass.
func (c *EnvelopeCipher) Decrypt(ctx context.Context, recordClass string, ciphertext []byte) ([]byte, error) {
	if recordClass == "" {
		return nil, errors.New("recordClass is required")
	}
	minLen := len(magicHeader) + 4 + nonceSize + 16
	if len(ciphertext) < minLen {
		return nil, errors.New("ciphertext too short")
	}
	if !bytes.Equal(ciphertext[:len(magicHeader)], []byte(magicHeader)) {
		return nil, errors.New("invalid ciphertext header")
	}

	ver := binary.BigEndian.Uint32(ciphertext[len(magicHeader) : len(magicHeader)+4])
	nonceStart := len(magicHeader) + 4
	nonce := ciphertext[nonceStart : nonceStart+nonceSize]
	sealed := ciphertext[nonceStart+nonceSize:]

	dek, err := c.getExistingDEK(ctx, recordClass, ver)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(dek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return gcm.Open(nil, nonce, sealed, aadFor(recordClass, ver))
}

func aadFor(recordClass string, version uint32) []byte {
	return []byte(fmt.Sprintf("%s:v%d", recordClass, version))
}

func (c *EnvelopeCipher) getOrCreateDEK(ctx context.Context, class string, ver uint32) ([]byte, error) {
	if dek, ok := c.getCachedDEK(class, ver); ok {
		return dek, nil
	}

	c.dekCreateMu.Lock()
	defer c.dekCreateMu.Unlock()

	if dek, ok := c.getCachedDEK(class, ver); ok {
		return dek, nil
	}

	wrapped, found, err := c.store.GetWrappedDEK(ctx, class, ver)
	if err != nil {
		return nil, err
	}
	if found {
		dek, err := c.kek.UnwrapDEK(ctx, wrapped)
		if err != nil {
			return nil, fmt.Errorf("unwrap dek: %w", err)
		}
		c.putCachedDEK(class, ver, dek)
		return dek, nil
	}

	dek := make([]byte, dekSize)
	if _, err := io.ReadFull(rand.Reader, dek); err != nil {
		return nil, err
	}
	wrapped, err = c.kek.WrapDEK(ctx, dek)
	if err != nil {
		return nil, fmt.Errorf("wrap new dek: %w", err)
	}
	if err := c.store.SaveWrappedDEK(ctx, class, ver, wrapped); err != nil {
		return nil, err
	}
	c.putCachedDEK(class, ver, dek)
	return dek, nil
}

func (c *EnvelopeCipher) getExistingDEK(ctx context.Context, class string, ver uint32) ([]byte, error) {
	if dek, ok := c.getCachedDEK(class, ver); ok {
		return dek, nil
	}
	wrapped, found, err := c.store.GetWrappedDEK(ctx, class, ver)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("dek not found for class %q version %d", class, ver)
	}
	dek, err := c.kek.UnwrapDEK(ctx, wrapped)
	if err != nil {
		return nil, fmt.Errorf("unwrap dek: %w", err)
	}
	c.putCachedDEK(class, ver, dek)
	return dek, nil
}

func (c *EnvelopeCipher) getCachedDEK(class string, ver uint32) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.cache[dekKey(class, ver)]
	if !ok || c.now().After(entry.expiresAt) {
		return nil, false
	}
	cp := make([]byte, len(entry.key))
	copy(cp, entry.key)
	return cp, true
}

func (c *EnvelopeCipher) putCachedDEK(class string, ver uint32, dek []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cp := make([]byte, len(dek))
	copy(cp, dek)
	c.cache[dekKey(class, ver)] = cachedDEK{
		key:       cp,
		expiresAt: c.now().Add(c.cacheTTL),
	}
}

// BlindIndex computes a deterministic HMAC-SHA256 hex digest for encrypted field lookups.
func BlindIndex(key []byte, value string) (string, error) {
	if len(key) < 16 {
		return "", errors.New("blind index key must be at least 16 bytes")
	}
	normalized := strings.ToLower(strings.TrimSpace(value))
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(normalized))
	return hex.EncodeToString(mac.Sum(nil)), nil
}
