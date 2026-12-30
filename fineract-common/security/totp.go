package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
)

// GenerateTOTPSecret returns a base32-encoded 20-byte random secret for 2FA TOTP (RFC 6238).
func GenerateTOTPSecret() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), nil
}

// ComputeTOTP calculates the 6-digit RFC 6238 TOTP code for secret at timestamp t (30s step).
func ComputeTOTP(secret string, t time.Time, digits int, step time.Duration) (string, error) {
	if digits <= 0 {
		digits = 6
	}
	if step <= 0 {
		step = 30 * time.Second
	}
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clean)
	if err != nil {
		return "", fmt.Errorf("invalid base32 TOTP secret: %w", err)
	}
	counter := uint64(t.UTC().Unix() / int64(step.Seconds()))
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac := hmac.New(sha1.New, key)
	_, _ = mac.Write(buf[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	binCode := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])
	mod := uint32(math.Pow10(digits))
	format := fmt.Sprintf("%%0%dd", digits)
	return fmt.Sprintf(format, binCode%mod), nil
}

// VerifyTOTP validates code against secret allowing +/- skew steps of clock drift.
func VerifyTOTP(secret, code string, t time.Time, skew int) bool {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return false
	}
	if skew < 0 {
		skew = 0
	}
	for i := -skew; i <= skew; i++ {
		candidate, err := ComputeTOTP(secret, t.Add(time.Duration(i)*30*time.Second), 6, 30*time.Second)
		if err != nil {
			return false
		}
		if hmac.Equal([]byte(candidate), []byte(code)) {
			return true
		}
	}
	return false
}

// ValidatePasswordPolicy validates password strength matching Fineract default regex policy.
func ValidatePasswordPolicy(password string, minLen, maxLen int, requireUpper, requireLower, requireDigit, requireSpecial bool) error {
	if minLen <= 0 {
		minLen = 6
	}
	if maxLen <= 0 {
		maxLen = 50
	}
	n := len([]rune(password))
	if n < minLen || n > maxLen {
		return fmt.Errorf("password length must be between %d and %d characters", minLen, maxLen)
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}
	if requireUpper && !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if requireLower && !hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}
	if requireDigit && !hasDigit {
		return fmt.Errorf("password must contain at least one digit")
	}
	if requireSpecial && !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}
	return nil
}
