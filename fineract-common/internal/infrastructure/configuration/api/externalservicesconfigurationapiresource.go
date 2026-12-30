package api

import (
	commandsservice "github.com/jbkolaka/fineract-go/fineract-common/internal/commands/service"
	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
	configurationservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// ExternalServicesConfigurationApiResource exposes the REST endpoints for
// external services configuration.
//
// Register the routes in your router as:
//
//	GET /v1/externalservice/{servicename}
//	PUT /v1/externalservice/{servicename}
type ExternalServicesConfigurationApiResource struct {
	context                                      PlatformSecurityContext
	externalServicePropertiesReadPlatformService configurationservice.ExternalServicesPropertiesReadPlatformService
	commandsSourceWritePlatformService           commandsservice.PortfolioCommandSourceWritePlatformService
}

func NewExternalServicesConfigurationApiResource(
	context PlatformSecurityContext,
	externalServicePropertiesReadPlatformService configurationservice.ExternalServicesPropertiesReadPlatformService,
	commandsSourceWritePlatformService commandsservice.PortfolioCommandSourceWritePlatformService,
) *ExternalServicesConfigurationApiResource {
	return &ExternalServicesConfigurationApiResource{
		context: context,
		externalServicePropertiesReadPlatformService: externalServicePropertiesReadPlatformService,
		commandsSourceWritePlatformService:           commandsSourceWritePlatformService,
	}
}

// RetrieveOne handles GET /v1/externalservice/{servicename}
func (r *ExternalServicesConfigurationApiResource) RetrieveOne(serviceName string, uriInfo *URIInfo) ([]*configurationdata.ExternalServicesPropertiesData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(ExternalServiceResourceName); err != nil {
		return nil, err
	}

	return r.externalServicePropertiesReadPlatformService.RetrieveOne(serviceName)
}

// UpdateExternalServiceProperties handles PUT /v1/externalservice/{servicename}
func (r *ExternalServicesConfigurationApiResource) UpdateExternalServiceProperties(serviceName, apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	commandRequest := commandsservice.NewCommandWrapperBuilder().UpdateExternalServiceProperties(serviceName).
		WithJSON(apiRequestBodyAsJSON).Build()
	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}
