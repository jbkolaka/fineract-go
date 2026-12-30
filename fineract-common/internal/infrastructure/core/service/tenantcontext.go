package service

// Tenant identifies the tenant currently bound to the request/thread context.
type Tenant struct {
	Identifier string `json:"identifier"`
	Name       string `json:"name"`
	TimezoneID string `json:"timezoneId,omitempty"`
	SchemaName string `json:"schemaName,omitempty"`
	TimeZone   string `json:"timeZone,omitempty"`
}

var currentTenant *Tenant

// SetTenant binds a tenant to the current context and returns the previous
// value, mirroring ThreadLocalContextUtil.
func SetTenant(tenant *Tenant) *Tenant {
	previous := currentTenant
	currentTenant = tenant
	return previous
}

// GetTenant returns the tenant bound to the current context, if any.
func GetTenant() *Tenant {
	return currentTenant
}

// TenantIdentifier returns the tenant identifier.
func (t *Tenant) TenantIdentifier() string {
	if t == nil {
		return ""
	}
	return t.Identifier
}
