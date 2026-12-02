package crypto

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mindwell-lk/mindwell/services/core/internal/platform/kms"
)

func testKEK(t *testing.T, hexKey string) *kms.FileKEKProvider {
	t.Helper()
	p, err := kms.NewFileKEKProviderFromBytes([]byte(hexKey))
	if err != nil {
		t.Fatalf("new file kek: %v", err)
	}
	return p
}

func TestEnvelopeRoundTripAndTamperDetection(t *testing.T) {
	ctx := context.Background()
	kekHex := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	kek := testKEK(t, kekHex)
	store := NewMemoryDEKStore()
	c, err := NewEnvelopeCipher(kek, store, 5*time.Minute)
	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	plaintext := []byte("sensitive intake answer: feeling anxious")
	ct, err := c.Encrypt(ctx, "intake", plaintext)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if bytes.Contains(ct, plaintext) {
		t.Fatal("ciphertext contains plaintext")
	}

	got, err := c.Decrypt(ctx, "intake", ct)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("plaintext mismatch: got %q, want %q", got, plaintext)
	}

	// Tamper with last byte of ciphertext
	tampered := append([]byte(nil), ct...)
	tampered[len(tampered)-1] ^= 0xFF
	if _, err := c.Decrypt(ctx, "intake", tampered); err == nil {
		t.Fatal("expected tamper error on modified ciphertext")
	}

	// Wrong record class must fail AAD check
	if _, err := c.Decrypt(ctx, "notes", ct); err == nil {
		t.Fatal("expected error when decrypting under wrong recordClass")
	}
}

func TestWrongKEKFailsDecrypt(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryDEKStore()
	c1, _ := NewEnvelopeCipher(testKEK(t, "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"), store, time.Minute)
	ct, err := c1.Encrypt(ctx, "notes", []byte("clinical note"))
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	// New cipher with different KEK and empty cache must fail to unwrap DEK
	c2, _ := NewEnvelopeCipher(testKEK(t, "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"), store, time.Minute)
	if _, err := c2.Decrypt(ctx, "notes", ct); err == nil {
		t.Fatal("expected error decrypting with wrong KEK")
	}
}

func TestKeyRotation(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryDEKStore()
	c, _ := NewEnvelopeCipher(testKEK(t, "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"), store, time.Minute)

	ctV1, err := c.Encrypt(ctx, "pii", []byte("v1-secret"))
	if err != nil {
		t.Fatalf("encrypt v1: %v", err)
	}

	if err := c.RotateKey(2); err != nil {
		t.Fatalf("rotate key: %v", err)
	}
	ctV2, err := c.Encrypt(ctx, "pii", []byte("v2-secret"))
	if err != nil {
		t.Fatalf("encrypt v2: %v", err)
	}

	// Both v1 and v2 decrypt cleanly
	p1, err := c.Decrypt(ctx, "pii", ctV1)
	if err != nil || string(p1) != "v1-secret" {
		t.Fatalf("decrypt v1 failed: %v %q", err, p1)
	}
	p2, err := c.Decrypt(ctx, "pii", ctV2)
	if err != nil || string(p2) != "v2-secret" {
		t.Fatalf("decrypt v2 failed: %v %q", err, p2)
	}
}

func TestDEKCacheExpiry(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryDEKStore()
	c, _ := NewEnvelopeCipher(testKEK(t, "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"), store, 5*time.Minute)

	now := time.Now()
	c.now = func() time.Time { return now }

	if _, err := c.Encrypt(ctx, "intake", []byte("hello")); err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if _, ok := c.getCachedDEK("intake", 1); !ok {
		t.Fatal("expected DEK to be cached")
	}

	now = now.Add(6 * time.Minute)
	if _, ok := c.getCachedDEK("intake", 1); ok {
		t.Fatal("expected DEK cache to expire after TTL")
	}
}

func TestBlindIndexAndNoKeyLogging(t *testing.T) {
	idx1, err := BlindIndex([]byte("0123456789abcdef0123456789abcdef"), " User@Example.LK ")
	if err != nil {
		t.Fatalf("blind index: %v", err)
	}
	idx2, err := BlindIndex([]byte("0123456789abcdef0123456789abcdef"), "user@example.lk")
	if err != nil {
		t.Fatalf("blind index: %v", err)
	}
	if idx1 != idx2 {
		t.Fatalf("expected normalized blind index match: %s != %s", idx1, idx2)
	}

	var buf bytes.Buffer
	kekHex := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	kek := testKEK(t, kekHex)
	c, _ := NewEnvelopeCipher(kek, NewMemoryDEKStore(), time.Minute)
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	logger.Info("crypto_init", "kek", kek, "cipher", c)
	if strings.Contains(buf.String(), kekHex) {
		t.Fatalf("plaintext KEK leaked into log: %s", buf.String())
	}
}

func TestConcurrentEncryptAndErrorPaths(t *testing.T) {
	ctx := context.Background()
	kek := testKEK(t, "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")

	if _, err := NewEnvelopeCipher(nil, NewMemoryDEKStore(), time.Minute); err == nil {
		t.Fatal("expected error for nil KEK")
	}
	if _, err := NewEnvelopeCipher(kek, nil, time.Minute); err == nil {
		t.Fatal("expected error for nil store")
	}

	store := NewMemoryDEKStore()
	c, err := NewEnvelopeCipher(kek, store, 0)
	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}
	if err := c.RotateKey(1); err == nil {
		t.Fatal("expected error rotating to non-increasing version")
	}
	if _, err := c.Encrypt(ctx, "", []byte("x")); err == nil {
		t.Fatal("expected error for empty recordClass on Encrypt")
	}
	if _, err := c.Decrypt(ctx, "", make([]byte, 64)); err == nil {
		t.Fatal("expected error for empty recordClass on Decrypt")
	}
	if _, err := c.Decrypt(ctx, "intake", []byte("short")); err == nil {
		t.Fatal("expected error for short ciphertext")
	}
	if _, err := c.Decrypt(ctx, "intake", make([]byte, 64)); err == nil {
		t.Fatal("expected error for invalid header")
	}
	if _, err := BlindIndex([]byte("short"), "a@b.com"); err == nil {
		t.Fatal("expected error for short blind index key")
	}

	// Concurrent Encrypt on fresh recordClass must produce ciphertexts decryptable by a fresh cipher (no cache)
	const n = 16
	cts := make([][]byte, n)
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(idx int) {
			defer wg.Done()
			ct, encErr := c.Encrypt(ctx, "room_concurrent", []byte("msg"))
			if encErr != nil {
				t.Errorf("concurrent encrypt %d: %v", idx, encErr)
				return
			}
			cts[idx] = ct
		}(i)
	}
	wg.Wait()

	fresh, _ := NewEnvelopeCipher(kek, store, time.Minute)
	for i, ct := range cts {
		pt, decErr := fresh.Decrypt(ctx, "room_concurrent", ct)
		if decErr != nil || string(pt) != "msg" {
			t.Fatalf("fresh decrypt %d failed: %v %q", i, decErr, pt)
		}
	}
}
