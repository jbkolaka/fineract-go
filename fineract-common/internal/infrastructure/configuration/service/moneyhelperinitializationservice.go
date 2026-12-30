package service

import (
	"log"

	configurationconstants "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/constants"
	configurationdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	monetarydomain "github.com/jbkolaka/fineract-go/fineract-common/internal/organisation/monetary/domain"
)

// MoneyHelperInitializationService initializes MoneyHelper configurations for
// multi-tenant environments. This service bridges the gap between global
// configuration and MoneyHelper's tenant-specific caching.
//
// Note: MoneyHelper rounding mode is immutable once initialized to maintain
// data integrity. Updates require application restart to take effect.
type MoneyHelperInitializationService struct {
	globalConfigurationRepository *configurationdomain.GlobalConfigurationRepositoryWrapper
}

func NewMoneyHelperInitializationService(
	globalConfigurationRepository *configurationdomain.GlobalConfigurationRepositoryWrapper,
) *MoneyHelperInitializationService {
	return &MoneyHelperInitializationService{
		globalConfigurationRepository: globalConfigurationRepository,
	}
}

// InitializeTenantRoundingMode initializes MoneyHelper for a specific tenant.
// This method should be called during tenant setup and whenever rounding mode
// configuration changes.
func (s *MoneyHelperInitializationService) InitializeTenantRoundingMode(tenant *service.Tenant) error {
	if tenant == nil {
		panic("Tenant cannot be null")
	}

	tenantIdentifier := tenant.TenantIdentifier()

	originalTenant := service.GetTenant()
	defer service.SetTenant(originalTenant)

	service.SetTenant(&service.Tenant{Identifier: tenant.TenantIdentifier()})

	roundingModeValue, err := s.getRoundingModeFromConfiguration()
	if err != nil {
		log.Printf("error: Failed to initialize MoneyHelper for tenant '%s': %v", tenantIdentifier, err)
		return err
	}

	monetarydomain.InitializeTenantRoundingMode(tenantIdentifier, roundingModeValue)
	return nil
}

// IsTenantInitialized checks if MoneyHelper is initialized for a tenant.
func (s *MoneyHelperInitializationService) IsTenantInitialized(tenantIdentifier string) bool {
	return monetarydomain.IsTenantInitialized(tenantIdentifier)
}

func (s *MoneyHelperInitializationService) IsTenantInitializedForTenant(tenant *service.Tenant) bool {
	return s.IsTenantInitialized(tenant.TenantIdentifier())
}

func (s *MoneyHelperInitializationService) getRoundingModeFromConfiguration() (int, error) {
	roundingModeProperty, err := s.globalConfigurationRepository.FindOneByNameWithNotFoundDetection(configurationconstants.RoundingMode)
	if err != nil {
		return 0, err
	}
	if roundingModeProperty.Value == nil {
		return 0, nil
	}
	return int(*roundingModeProperty.Value), nil
}
