// Package service provides the security-context contract used by translated
// platform services.
package service

import publicsecurity "github.com/jbkolaka/fineract-go/fineract-common/security"

// PlatformSecurityContext resolves the authenticated user for a command or
// query.
type PlatformSecurityContext interface {
	AuthenticatedUser() (*publicsecurity.AuthenticatedUser, error)
}
