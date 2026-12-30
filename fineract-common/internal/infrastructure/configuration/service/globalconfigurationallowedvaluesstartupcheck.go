package service

import (
	"log"

	configurationdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/domain"
	coredomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	tenantservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service/tenant"
)

// GlobalConfigurationAllowedValuesStartupCheck warns at startup about
// restricted global configurations whose stored stringValue is blank or not
// allowed. Such a value is left untouched in the database; it is read as the
// configuration's default, or fails to be read if the configuration has none
// (see AllowedValues.Resolve), so the operator should correct it through the
// API.
//
// Never fails the startup: the check only reads and logs.
type GlobalConfigurationAllowedValuesStartupCheck struct {
	tenantDetailsService          tenantservice.TenantDetailsService
	globalConfigurationRepository configurationdomain.GlobalConfigurationRepository
}

func NewGlobalConfigurationAllowedValuesStartupCheck(
	tenantDetailsService tenantservice.TenantDetailsService,
	globalConfigurationRepository configurationdomain.GlobalConfigurationRepository,
) *GlobalConfigurationAllowedValuesStartupCheck {
	return &GlobalConfigurationAllowedValuesStartupCheck{
		tenantDetailsService:          tenantDetailsService,
		globalConfigurationRepository: globalConfigurationRepository,
	}
}

// AfterPropertiesSet is the Go equivalent of the InitializingBean.afterPropertiesSet
// lifecycle hook. In Java it is run by Spring after bean initialization; in Go
// call it explicitly during application startup.
func (c *GlobalConfigurationAllowedValuesStartupCheck) AfterPropertiesSet() error {
	for _, tenant := range c.tenantDetailsService.FindAllTenants() {
		c.checkTenant(tenant)
	}
	return nil
}

func (c *GlobalConfigurationAllowedValuesStartupCheck) checkTenant(tenant *coredomain.FineractPlatformTenant) {
	originalTenant := service.GetTenant()
	defer func() {
		service.SetTenant(originalTenant)
	}()
	defer func() {
		if r := recover(); r != nil {
			log.Printf("warn: Could not check the restricted global configurations of tenant %s: %v", tenant.TenantIdentifier(), r)
		}
	}()

	service.SetTenant(&service.Tenant{Identifier: tenant.TenantIdentifier()})
	for _, allowedValues := range configurationdomain.AllAllowedValues() {
		property, err := c.globalConfigurationRepository.FindOneByName(allowedValues.ConfigName())
		if err != nil || property == nil || allowedValues.IsAllowed(property.StringValue) {
			continue
		}
		if allowedValues.HasDefault() {
			log.Printf("warn: Global configuration %s of tenant %s holds '%s', which is not one of %v; '%s' is used instead",
				allowedValues.ConfigName(), tenant.TenantIdentifier(), derefString(property.StringValue),
				allowedValues.Values(), allowedValues.DefaultValue())
		} else {
			log.Printf("error: Global configuration %s of tenant %s holds '%s', which is not one of %v; operations that read it fail until it is corrected",
				allowedValues.ConfigName(), tenant.TenantIdentifier(), derefString(property.StringValue), allowedValues.Values())
		}
	}
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
