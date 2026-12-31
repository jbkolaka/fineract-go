// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/MDCWrapper.java
package service

import "context"

type mdcKey struct{}

// MDCWrapper mirrors org.apache.fineract.infrastructure.core.service.MDCWrapper.
type MDCWrapper struct {
	values map[string]string
}

// NewMDCWrapper creates a new MDC wrapper.
func NewMDCWrapper() *MDCWrapper {
	return &MDCWrapper{values: map[string]string{}}
}

func (m *MDCWrapper) Put(key, val string) {
	if m.values == nil {
		m.values = map[string]string{}
	}
	m.values[key] = val
}

func (m *MDCWrapper) Remove(key string) {
	delete(m.values, key)
}

func (m *MDCWrapper) Get(key string) string {
	if m.values == nil {
		return ""
	}
	return m.values[key]
}

// MDCFromContext retrieves an MDC wrapper from context.
func MDCFromContext(ctx context.Context) *MDCWrapper {
	if v, ok := ctx.Value(mdcKey{}).(*MDCWrapper); ok {
		return v
	}
	return NewMDCWrapper()
}

// WithMDC stores an MDC wrapper in context.
func WithMDC(ctx context.Context, mdc *MDCWrapper) context.Context {
	return context.WithValue(ctx, mdcKey{}, mdc)
}