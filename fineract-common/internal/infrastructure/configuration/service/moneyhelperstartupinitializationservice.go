package service

import (
	"log"

	service "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	tenantservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service/tenant"
)

// MoneyHelperStartupInitializationService initializes MoneyHelper for all
// tenants during application startup. This service runs after the application
// is fully started to ensure all database migrations and tenant configurations
// are complete.
type MoneyHelperStartupInitializationService struct {
	tenantDetailsService             tenantservice.TenantDetailsService
	moneyHelperInitializationService *MoneyHelperInitializationService
}

func NewMoneyHelperStartupInitializationService(
	tenantDetailsService tenantservice.TenantDetailsService,
	moneyHelperInitializationService *MoneyHelperInitializationService,
) *MoneyHelperStartupInitializationService {
	return &MoneyHelperStartupInitializationService{
		tenantDetailsService:             tenantDetailsService,
		moneyHelperInitializationService: moneyHelperInitializationService,
	}
}

// AfterPropertiesSet initializes MoneyHelper for all tenants after the
// application is ready. If it fails (for any reason), it will fail the
// application startup.
func (s *MoneyHelperStartupInitializationService) AfterPropertiesSet() error {
	log.Printf("info: Starting MoneyHelper initialization for all tenants...")

	tenants := s.tenantDetailsService.FindAllTenants()
	if len(tenants) == 0 {
		log.Printf("warn: No tenants found during MoneyHelper initialization")
		return nil
	}

	for _, tenant := range tenants {
		tenantIdentifier := tenant.TenantIdentifier()
		// Check if already initialized (in case of restart scenarios)
		if s.moneyHelperInitializationService.IsTenantInitialized(tenantIdentifier) {
			log.Printf("debug: MoneyHelper already initialized for tenant: %s", tenantIdentifier)
			continue
		}
		// Initialize MoneyHelper for this tenant
		if err := s.moneyHelperInitializationService.InitializeTenantRoundingMode(&service.Tenant{Identifier: tenant.TenantIdentifier()}); err != nil {
			return err
		}
	}
	log.Printf("info: MoneyHelper initialization completed")
	return nil
}
