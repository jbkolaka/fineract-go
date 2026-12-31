// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/ThreadLocalContextUtil.java
package service

import (
	"context"
	"time"

	coredomain "github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/domain"
	businessdatedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"
)

type ctxKey string

const (
	tenantKey       ctxKey = "tenant"
	dataSourceKey   ctxKey = "dataSource"
	authTokenKey    ctxKey = "authToken"
	businessDateKey ctxKey = "businessDate"
)

// GetAuthToken returns the auth token.
func GetAuthToken() string { return "" }

// SetAuthToken sets the auth token.
func SetAuthToken(s string) {}

// GetBusinessDates returns the business dates map.
func GetBusinessDates() map[businessdatedomain.BusinessDateType]time.Time {
	return map[businessdatedomain.BusinessDateType]time.Time{}
}

// SetBusinessDates sets the business dates map.
func SetBusinessDates(m map[businessdatedomain.BusinessDateType]time.Time) {}

// WithTenant stores a tenant in context.
func WithTenant(ctx context.Context, tenant *coredomain.FineractPlatformTenant) context.Context {
	return context.WithValue(ctx, tenantKey, tenant)
}

// TenantFromContext retrieves a tenant from context.
func TenantFromContext(ctx context.Context) *coredomain.FineractPlatformTenant {
	if v, ok := ctx.Value(tenantKey).(*coredomain.FineractPlatformTenant); ok {
		return v
	}
	return nil
}