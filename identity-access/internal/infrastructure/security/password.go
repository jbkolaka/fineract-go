// Package security holds the Go translation of org.apache.fineract.infrastructure.security
// password encoding, token generation and authenticated user data.
package security

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// EncodePassword mirrors DefaultPlatformPasswordEncoder.encode using Spring's
// DelegatingPasswordEncoder with the default "bcrypt" id.
func EncodePassword(rawPassword string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return "{bcrypt}" + string(hash), nil
}

// MatchesPassword mirrors DefaultPlatformPasswordEncoder.matches.
// A hash without a "{id}" prefix never matches. Supported ids: bcrypt and noop.
func MatchesPassword(rawPassword, encodedPassword string) bool {
	if encodedPassword == "" || !strings.HasPrefix(encodedPassword, "{") {
		return false
	}
	end := strings.Index(encodedPassword, "}")
	if end < 0 {
		return false
	}
	id := encodedPassword[1:end]
	value := encodedPassword[end+1:]
	switch id {
	case "bcrypt":
		return bcrypt.CompareHashAndPassword([]byte(value), []byte(rawPassword)) == nil
	case "noop":
		return value == rawPassword
	default:
		return false
	}
}

// RandomPasswordGenerator mirrors RandomPasswordGenerator.
func RandomPasswordGenerator(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	out := make([]byte, length)
	buf := make([]byte, length)
	_, err := rand.Read(buf)
	for i := range out {
		if err != nil {
			out[i] = 'a'
			continue
		}
		out[i] = chars[int(buf[i])%len(chars)]
	}
	return string(out)
}

// UUIDAccessTokenGenerationService mirrors UUIDAccessTokenGenerationService.generateRandomToken:
// random UUID string with dashes removed.
func GenerateRandomToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return hex.EncodeToString(b[:]), nil
}

// Base64EncodedAuthenticationKey mirrors AuthenticationApiResource:
// Base64(username + ":" + password).
func Base64EncodedAuthenticationKey(username, password string) string {
	return base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
}
