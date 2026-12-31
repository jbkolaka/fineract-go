package service

const CONTEXT_TENANTS = "tenants"

var dataSourceContext string

// SetDataSourceContext binds the current data source context and returns the previous value.
func SetDataSourceContext(ctx string) string {
	previous := dataSourceContext
	dataSourceContext = ctx
	return previous
}

// GetDataSourceContext returns the current data source context.
func GetDataSourceContext() string {
	return dataSourceContext
}

// Tenant identifies the tenant currently bound to the request/thread context.
type Tenant struct {
	Identifier      string                              `json:"identifier"`
	TenantIdentifier string                              `json:"tenantIdentifier"`
	Name        string                              `json:"name"`
	TimezoneID  string                              `json:"timezoneId,omitempty"`
	SchemaName  string                              `json:"schemaName,omitempty"`
	TimeZone    string                              `json:"timeZone,omitempty"`
	Connection  any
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

