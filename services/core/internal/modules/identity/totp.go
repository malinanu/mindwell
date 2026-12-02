package identity

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/pquerna/otp/totp"
)

const recoveryCodeCount = 10

// GenerateTOTP creates a new TOTP secret, otpauth URI, and 10 single-use recovery codes.
func GenerateTOTP(accountLabel string) (secret, otpauthURI string, recoveryCodes []string, err error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "MindWell Sri Lanka",
		AccountName: accountLabel,
	})
	if err != nil {
		return "", "", nil, fmt.Errorf("generate totp key: %w", err)
	}
	codes := make([]string, recoveryCodeCount)
	for i := range codes {
		b := make([]byte, 5)
		if _, err := rand.Read(b); err != nil {
			return "", "", nil, fmt.Errorf("generate recovery code: %w", err)
		}
		h := strings.ToUpper(hex.EncodeToString(b))
		codes[i] = h[:5] + "-" + h[5:]
	}
	return key.Secret(), key.URL(), codes, nil
}

// ValidateTOTP checks a 6-digit TOTP code against the base32 secret.
func ValidateTOTP(code, secret string) bool {
	return totp.Validate(strings.TrimSpace(code), secret)
}

// HashRecoveryCode hashes a recovery code for storage and comparison.
func HashRecoveryCode(code string) string {
	normalized := strings.ToUpper(strings.TrimSpace(code))
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

// ConsumeRecoveryCode checks whether code matches any remaining hashed code and returns the remaining slice.
func ConsumeRecoveryCode(code string, hashedCodes []string) (matched bool, remaining []string) {
	target := HashRecoveryCode(code)
	remaining = make([]string, 0, len(hashedCodes))
	for _, h := range hashedCodes {
		if !matched && h == target {
			matched = true
			continue
		}
		remaining = append(remaining, h)
	}
	return matched, remaining
}
