package api

import (
	commandsservice "github.com/jbkolaka/fineract-go/fineract-common/internal/commands/service"
	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
	configurationservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// GlobalConfigurationApiResource exposes the REST endpoints for global
// configuration.
//
// Register the routes in your router as:
//
//	GET /v1/configurations
//	GET /v1/configurations/{configId}
//	GET /v1/configurations/name/{name}
//	PUT /v1/configurations/{configId}
//	PUT /v1/configurations/name/{configName}
type GlobalConfigurationApiResource struct {
	context                            PlatformSecurityContext
	readPlatformService                configurationservice.ConfigurationReadPlatformService
	commandsSourceWritePlatformService commandsservice.PortfolioCommandSourceWritePlatformService
}

const resourceNameForPermissions = "CONFIGURATION"

func NewGlobalConfigurationApiResource(
	context PlatformSecurityContext,
	readPlatformService configurationservice.ConfigurationReadPlatformService,
	commandsSourceWritePlatformService commandsservice.PortfolioCommandSourceWritePlatformService,
) *GlobalConfigurationApiResource {
	return &GlobalConfigurationApiResource{
		context:                            context,
		readPlatformService:                readPlatformService,
		commandsSourceWritePlatformService: commandsSourceWritePlatformService,
	}
}

// RetrieveConfiguration handles GET /v1/configurations
func (r *GlobalConfigurationApiResource) RetrieveConfiguration(uriInfo *URIInfo, survey bool) (*configurationdata.GlobalConfigurationData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(resourceNameForPermissions); err != nil {
		return nil, err
	}
	return r.readPlatformService.RetrieveGlobalConfiguration(survey)
}

// RetrieveOne handles GET /v1/configurations/{configId}
func (r *GlobalConfigurationApiResource) RetrieveOne(configID int64, uriInfo *URIInfo) (*configurationdata.GlobalConfigurationPropertyData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(resourceNameForPermissions); err != nil {
		return nil, err
	}
	return r.readPlatformService.RetrieveGlobalConfigurationByID(configID)
}

// RetrieveOneByName handles GET /v1/configurations/name/{name}
func (r *GlobalConfigurationApiResource) RetrieveOneByName(name string, uriInfo *URIInfo) (*configurationdata.GlobalConfigurationPropertyData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(resourceNameForPermissions); err != nil {
		return nil, err
	}
	return r.readPlatformService.RetrieveGlobalConfigurationByName(name)
}

// UpdateConfiguration handles PUT /v1/configurations/{configId}
func (r *GlobalConfigurationApiResource) UpdateConfiguration(configID int64, apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	commandRequest := commandsservice.NewCommandWrapperBuilder().
		UpdateGlobalConfiguration(configID).
		WithJSON(apiRequestBodyAsJSON).
		Build()
	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// UpdateConfigurationByName handles PUT /v1/configurations/name/{configName}
func (r *GlobalConfigurationApiResource) UpdateConfigurationByName(configName, apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	// TODO: Would be better to support string based identifier in Commands and
	// resolve the entity by name in the service.
	configurationData, err := r.readPlatformService.RetrieveGlobalConfigurationByName(configName)
	if err != nil {
		return nil, err
	}

	commandRequest := commandsservice.NewCommandWrapperBuilder().
		UpdateGlobalConfiguration(configurationData.ID).
		WithJSON(apiRequestBodyAsJSON).
		Build()
	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}
