package coredomain

import securitydomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/security/domain"

// TenantOidcConfig holds the per-tenant OIDC/IdP configuration stored in the
// master database (m_tenant_oidc_config). One record per tenant; the issuerUri
// is the resolution key matched against the JWT 'iss' claim.
type TenantOidcConfig struct {
	ID           *int64
	TenantID     string
	ProviderType securitydomain.OidcFederationType
	IssuerURI    string
	ClientID     string
	// ClientSecret is stored AES-256-GCM encrypted; never exposed in API responses.
	ClientSecret string
	// JWKSURI is optional: if empty, derived from issuerUri via OIDC discovery.
	JWKSURI               string
	UsernameClaim         string
	Scopes                string
	PostLogoutRedirectURI string
	Enabled               bool
}

func NewTenantOidcConfig() *TenantOidcConfig {
	return &TenantOidcConfig{}
}

func (c *TenantOidcConfig) Equal(other *TenantOidcConfig) bool {
	if c == nil && other == nil {
		return true
	}
	if c == nil || other == nil {
		return false
	}
	return c.IssuerURI == other.IssuerURI
}
