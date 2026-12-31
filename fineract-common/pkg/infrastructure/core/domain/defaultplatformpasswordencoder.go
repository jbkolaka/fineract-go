package coredomain

import (
	"strings"

	securitydomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/security/domain"
)

// PasswordEncoder encodes and verifies user passwords.
type PasswordEncoder interface {
	Encode(rawPassword string) string
	Matches(rawPassword, encodedPassword string) bool
}

// DefaultPlatformPasswordEncoder implements PlatformPasswordEncoder.
type DefaultPlatformPasswordEncoder struct {
	passwordEncoder PasswordEncoder
}

func NewDefaultPlatformPasswordEncoder(passwordEncoder PasswordEncoder) *DefaultPlatformPasswordEncoder {
	return &DefaultPlatformPasswordEncoder{passwordEncoder: passwordEncoder}
}

func (e *DefaultPlatformPasswordEncoder) Encode(appUser securitydomain.PlatformUser) string {
	return e.passwordEncoder.Encode(appUser.Password())
}

func (e *DefaultPlatformPasswordEncoder) Matches(rawPassword, encodedPassword string) bool {
	// A DelegatingPasswordEncoder picks the algorithm from the stored hash's
	// "{id}" prefix and throws when it is missing. A hash without that prefix
	// cannot be verified, so treat it as a non-match instead of surfacing the
	// exception as a 500 to every caller.
	if encodedPassword == "" || !strings.HasPrefix(encodedPassword, "{") {
		return false
	}
	return e.passwordEncoder.Matches(rawPassword, encodedPassword)
}
