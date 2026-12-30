package service

import coreservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"

// MoneyHelperInitializationService initializes money settings for a tenant.
type MoneyHelperInitializationService interface {
	InitializeTenantRoundingMode(tenant *coreservice.Tenant) error
}
