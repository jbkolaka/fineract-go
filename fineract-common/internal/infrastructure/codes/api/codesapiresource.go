package api

import (
	commandsservice "github.com/jbkolaka/fineract-go/fineract-common/internal/commands/service"
	codedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/data"
	codeservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// CodesApiResource exposes the REST endpoints for codes.
//
// In Java this is a JAX-RS @Path resource with Spring @Component and Swagger
// annotations. Register the routes in your router as:
//
//	GET    /v1/codes
//	POST   /v1/codes
//	GET    /v1/codes/{codeId}
//	GET    /v1/codes/name/{codeName}
//	PUT    /v1/codes/{codeId}
//	DELETE /v1/codes/{codeId}
type CodesApiResource struct {
	context                            PlatformSecurityContext
	readPlatformService                codeservice.CodeReadPlatformService
	commandsSourceWritePlatformService commandsservice.PortfolioCommandSourceWritePlatformService
}

const resourceNameForPermissions = "CODE"

func NewCodesApiResource(
	context PlatformSecurityContext,
	readPlatformService codeservice.CodeReadPlatformService,
	commandsSourceWritePlatformService commandsservice.PortfolioCommandSourceWritePlatformService,
) *CodesApiResource {
	return &CodesApiResource{
		context:                            context,
		readPlatformService:                readPlatformService,
		commandsSourceWritePlatformService: commandsSourceWritePlatformService,
	}
}

// RetrieveCodes handles GET /v1/codes
func (r *CodesApiResource) RetrieveCodes(uriInfo *URIInfo) ([]*codedata.CodeData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(resourceNameForPermissions); err != nil {
		return nil, err
	}

	return r.readPlatformService.RetrieveAllCodes()
}

// CreateCode handles POST /v1/codes
func (r *CodesApiResource) CreateCode(apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	commandRequest := commandsservice.NewCommandWrapperBuilder().CreateCode().WithJSON(apiRequestBodyAsJSON).Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// RetrieveCode handles GET /v1/codes/{codeId}
func (r *CodesApiResource) RetrieveCode(codeID int64, uriInfo *URIInfo) (*codedata.CodeData, error) {
	return r.readPlatformService.RetrieveCode(codeID)
}

// RetrieveCodeByName handles GET /v1/codes/name/{codeName}
func (r *CodesApiResource) RetrieveCodeByName(codeName string, uriInfo *URIInfo) (*codedata.CodeData, error) {
	return r.readPlatformService.RetrieveCodeByName(codeName)
}

// UpdateCode handles PUT /v1/codes/{codeId}
func (r *CodesApiResource) UpdateCode(codeID int64, apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	commandRequest := commandsservice.NewCommandWrapperBuilder().UpdateCode(codeID).WithJSON(apiRequestBodyAsJSON).Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// DeleteCode handles DELETE /v1/codes/{codeId}
func (r *CodesApiResource) DeleteCode(codeID int64) (*data.CommandProcessingResult, error) {
	commandRequest := commandsservice.NewCommandWrapperBuilder().DeleteCode(codeID).Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}
