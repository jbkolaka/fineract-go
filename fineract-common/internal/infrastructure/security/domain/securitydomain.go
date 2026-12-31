package domain

// PlatformUser is the credential-bearing contract implemented by application
// users.
type PlatformUser interface {
	Password() string
}

// OidcFederationType is the type of OIDC identity federation configured for a
// tenant.
type OidcFederationType string
