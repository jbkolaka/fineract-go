package logging

import "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"

// TenantIdentifierLoggingConverter is a logging converter that resolves the
// current tenant identifier.
//
// In Java this is a Logback ClassicConverter plugged into the logging pattern
// (e.g. %tenantId in the pattern layout). Go has no Logback and no
// pattern-layout converter SPI — the Go equivalent depends on the logging
// library:
//   - log/slog: a custom slog.Handler or a LogValuer on the tenant type, or
//     adding the tenant identifier as a context attribute (slog.Attr) at the
//     log call site / in a handler that reads the request context;
//   - zap: a zapcore.Field added by a wrapper (e.g. from the request context) or
//     a custom encoder;
//   - zerolog: the field added to the event context (zerolog.Ctx(ctx) with the
//     tenant id set in the context).
//
// The Go conversion keeps the resolution logic; the logging-plugin wiring is
// your logging library's.
type TenantIdentifierLoggingConverter struct{}

func NewTenantIdentifierLoggingConverter() *TenantIdentifierLoggingConverter {
	return &TenantIdentifierLoggingConverter{}
}

// Convert returns the current tenant identifier, or "no-tenant" if no tenant is
// set in the context.
func (c *TenantIdentifierLoggingConverter) Convert() string {
	if tenant := service.GetTenant(); tenant != nil {
		return tenant.TenantIdentifier
	}
	return "no-tenant"
}
