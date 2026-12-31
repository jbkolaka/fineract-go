package coredomain

import (
	"time"

	businessdatedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"
)

// FineractContext is the Fineract execution context.
type FineractContext struct {
	ContextHolder       string
	TenantContext       *FineractPlatformTenant
	AuthTokenContext    string
	BusinessDateContext map[businessdatedomain.BusinessDateType]time.Time
	ActionContext       ActionContext
}

func NewFineractContext(contextHolder string, tenantContext *FineractPlatformTenant, authTokenContext string,
	businessDateContext map[businessdatedomain.BusinessDateType]time.Time, actionContext ActionContext) *FineractContext {
	return &FineractContext{
		ContextHolder:       contextHolder,
		TenantContext:       tenantContext,
		AuthTokenContext:    authTokenContext,
		BusinessDateContext: businessDateContext,
		ActionContext:       actionContext,
	}
}

func (c *FineractContext) Equal(other *FineractContext) bool {
	// Compare fields as per the Java @EqualsAndHashCode
	if c == nil && other == nil {
		return true
	}
	if c == nil || other == nil {
		return false
	}
	return c.ContextHolder == other.ContextHolder &&
		c.TenantContext.Equal(other.TenantContext) &&
		c.AuthTokenContext == other.AuthTokenContext &&
		c.ActionContext == other.ActionContext
}
