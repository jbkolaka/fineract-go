package service

import (
	"log"
	"regexp"

	configurationexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/exception"
	coredomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	tenantservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service/tenant"
)

var globalConfigurationNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// GlobalConfigurationValidationService validates the names of global
// configurations at startup.
type GlobalConfigurationValidationService struct {
	tenantDetailsService tenantservice.TenantDetailsService
	jdbcTemplateFactory  service.JdbcTemplateFactory
}

func NewGlobalConfigurationValidationService(
	tenantDetailsService tenantservice.TenantDetailsService,
	jdbcTemplateFactory service.JdbcTemplateFactory,
) *GlobalConfigurationValidationService {
	return &GlobalConfigurationValidationService{
		tenantDetailsService: tenantDetailsService,
		jdbcTemplateFactory:  jdbcTemplateFactory,
	}
}

func (s *GlobalConfigurationValidationService) AfterPropertiesSet() error {
	return s.validateGlobalConfigurationNames()
}

func (s *GlobalConfigurationValidationService) validateGlobalConfigurationNames() error {
	tenants := s.tenantDetailsService.FindAllTenants()
	if len(tenants) > 0 {
		for _, tenant := range tenants {
			service.SetTenant(&service.Tenant{Identifier: tenant.TenantIdentifier()})
			if err := s.validateGlobalConfigurationForIndividualTenant(tenant); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *GlobalConfigurationValidationService) validateGlobalConfigurationForIndividualTenant(tenant *coredomain.FineractPlatformTenant) error {
	log.Printf("debug: Validating global configuration for %s", tenant.TenantIdentifier())
	globalConfigurationNames, err := s.getGlobalConfigurationNames(tenant)
	if err != nil {
		return err
	}

	for _, globalConfigurationName := range globalConfigurationNames {
		if !globalConfigurationNamePattern.MatchString(globalConfigurationName) {
			return configurationexception.NewGlobalConfigurationException(globalConfigurationName)
		}
	}
	return nil
}

func (s *GlobalConfigurationValidationService) getGlobalConfigurationNames(tenant *coredomain.FineractPlatformTenant) ([]string, error) {
	jdbcTemplate := s.jdbcTemplateFactory.Create(tenant)
	return jdbcTemplate.QueryForListString("select gc.name as name from c_configuration gc")
}
