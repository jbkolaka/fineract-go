package auditing

import (
	"context"
	"time"
)

// ThreadLocalDateTimeProvider is a DateTimeProvider that resolves to whichever
// provider the current goroutine selected.
//
// Java uses a ThreadLocal to hold the per-thread selection because the
// CustomAuditingHandler singleton is shared by every request thread. Go has no
// thread-local storage — the idiomatic equivalent is to pass the selection
// through a context.Context. The functions below use a context-based selection
// keyed by a package-private context key.
type contextKey struct{}

// ThreadLocalDateTimeProviderInstance is the singleton instance.
var ThreadLocalDateTimeProviderInstance = &ThreadLocalDateTimeProvider{}

type ThreadLocalDateTimeProvider struct{}

// WithDateTimeProvider returns a context carrying the selected provider.
func WithDateTimeProvider(ctx context.Context, provider DateTimeProvider) context.Context {
	return context.WithValue(ctx, contextKey{}, provider)
}

// DateTimeProviderFromContext returns the provider selected in the context, or
// the local-time default if none was selected.
func DateTimeProviderFromContext(ctx context.Context) DateTimeProvider {
	if provider, ok := ctx.Value(contextKey{}).(DateTimeProvider); ok && provider != nil {
		return provider
	}
	return CustomDateTimeProviderInstance
}

// DateTimeProvider is the DateTimeProvider interface.
type DateTimeProvider interface {
	GetNow() *time.Time
}

// GetNow returns the current time according to the context-selected provider.
func (p *ThreadLocalDateTimeProvider) GetNow(ctx context.Context) *time.Time {
	return DateTimeProviderFromContext(ctx).GetNow()
}
