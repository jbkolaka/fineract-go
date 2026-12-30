package domain

// FineractPlatformTenant is the platform tenant entity.
type FineractPlatformTenant struct {
	Identifier string
	Name        string
}

// TenantIdentifier returns the tenant identifier.
func (t *FineractPlatformTenant) TenantIdentifier() string {
	if t == nil {
		return ""
	}
	return t.Identifier
}
