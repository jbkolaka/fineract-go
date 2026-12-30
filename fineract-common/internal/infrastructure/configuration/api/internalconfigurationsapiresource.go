package api

import (
	"log"

	configurationdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/domain"
	configurationservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// InternalConfigurationsApiResource exposes internal configuration endpoints.
// It is only enabled in the TEST profile.
//
// Register the route in your router as:
//
//	PUT /v1/internal/configurations/name/{configName}/value/{configValue}
type InternalConfigurationsApiResource struct {
	repository                       configurationdomain.GlobalConfigurationRepositoryWrapper
	moneyHelperInitializationService configurationservice.MoneyHelperInitializationService
}

func NewInternalConfigurationsApiResource(
	repository configurationdomain.GlobalConfigurationRepositoryWrapper,
	moneyHelperInitializationService configurationservice.MoneyHelperInitializationService,
) *InternalConfigurationsApiResource {
	return &InternalConfigurationsApiResource{
		repository:                       repository,
		moneyHelperInitializationService: moneyHelperInitializationService,
	}
}

// AfterPropertiesSet is the Go equivalent of the InitializingBean.afterPropertiesSet
// lifecycle hook. In Java it is annotated with @Override and run by Spring after
// bean initialization; in Go call it explicitly during application startup.
func (r *InternalConfigurationsApiResource) AfterPropertiesSet() error {
	log.Printf("warn: ------------------------------------------------------------")
	log.Printf("warn:                                                             ")
	log.Printf("warn: DO NOT USE THIS IN PRODUCTION!")
	log.Printf("warn: Internal Config services mode is enabled")
	log.Printf("warn: DO NOT USE THIS IN PRODUCTION!")
	log.Printf("warn:                                                             ")
	log.Printf("warn: ------------------------------------------------------------")
	return nil
}

// UpdateGlobalConfiguration handles
// PUT /v1/internal/configurations/name/{configName}/value/{configValue}
func (r *InternalConfigurationsApiResource) UpdateGlobalConfiguration(configName string, configValue int64) error {
	log.Printf("warn: ------------------------------------------------------------")
	log.Printf("warn:                                                             ")
	log.Printf("warn: Update trap-door config: %s", configName)
	log.Printf("warn:                                                             ")
	log.Printf("warn: ------------------------------------------------------------")

	config, err := r.repository.FindOneByNameForUpdateWithNotFoundDetection(configName)
	if err != nil {
		return err
	}
	config.SetValue(&configValue)
	if err := r.repository.Save(config); err != nil {
		return err
	}
	log.Printf("warn: Config %s updated to %d", config.Name(), config.Value())
	if err := r.repository.RemoveFromCache(); err != nil {
		return err
	}

	// Update MoneyHelper when rounding mode configuration changes
	if configurationdomain.RoundingMode == configName {
		currentTenant := service.GetTenant()
		if currentTenant != nil {
			if err := r.moneyHelperInitializationService.InitializeTenantRoundingMode(currentTenant); err != nil {
				return err
			}
		}
	}

	return nil
}
