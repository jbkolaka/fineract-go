package tenant

import (
	coredomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// TenantDetailsService is the contract for loading tenant details.
type TenantDetailsService interface {
	FindAllTenants() []*coredomain.FineractPlatformTenant
}
