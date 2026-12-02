package identity

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // HIBP k-anonymity API requires SHA-1 prefix
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	MinPasswordLength = 10
	argonTime         = 2
	argonMemory       = 64 * 1024
	argonThreads      = 2
	argonKeyLen       = 32
	argonSaltLen      = 16
)

var (
	ErrPasswordTooShort = errors.New("password must be at least 10 characters")
	ErrPasswordBreached = errors.New("password has appeared in a known data breach")
)

// HashPassword hashes a plaintext password using argon2id.
func HashPassword(password string) (string, error) {
	if len(password) < MinPasswordLength {
		return "", ErrPasswordTooShort
	}
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemory,
		argonTime,
		argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

// VerifyPassword verifies a plaintext password against an argon2id encoded hash.
func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var mem uint32
	var t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &mem, &t, &p); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	if len(expectedHash) == 0 || len(expectedHash) > 1024 {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, t, mem, p, uint32(len(expectedHash))) //nolint:gosec // bounded length checked above
	return subtle.ConstantTimeCompare(actual, expectedHash) == 1
}

// BreachChecker checks whether a password appears in known breaches using k-anonymity.
type BreachChecker interface {
	IsBreached(ctx context.Context, password string) (bool, error)
}

// HIBPBreachChecker queries the HaveIBeenPwned k-anonymity range API.
type HIBPBreachChecker struct {
	endpoint string
	client   *http.Client
}

// NewHIBPBreachChecker creates an HIBPBreachChecker.
func NewHIBPBreachChecker() *HIBPBreachChecker {
	return &HIBPBreachChecker{
		endpoint: "https://api.pwnedpasswords.com/range/",
		client:   &http.Client{Timeout: 5 * time.Second},
	}
}

// IsBreached hashes the password with SHA-1 and checks the 5-char prefix range.
func (h *HIBPBreachChecker) IsBreached(ctx context.Context, password string) (bool, error) {
	sum := sha1.Sum([]byte(password)) //nolint:gosec // HIBP k-anonymity API requires SHA-1 prefix
	hexHash := strings.ToUpper(hex.EncodeToString(sum[:]))
	prefix, suffix := hexHash[:5], hexHash[5:]

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.endpoint+prefix, nil)
	if err != nil {
		return false, err
	}
	resp, err := h.client.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("hibp status %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 && strings.EqualFold(strings.TrimSpace(parts[0]), suffix) {
			return true, nil
		}
	}
	return false, scanner.Err()
}

// FakeBreachChecker is a deterministic BreachChecker for tests and offline environments.
type FakeBreachChecker struct {
	Breached map[string]bool
}

// IsBreached checks the configured map.
func (f *FakeBreachChecker) IsBreached(_ context.Context, password string) (bool, error) {
	if f == nil || f.Breached == nil {
		return false, nil
	}
	return f.Breached[password], nil
}
