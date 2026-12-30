package api

import (
	commandsservice "github.com/jbkolaka/fineract-go/fineract-common/internal/commands/service"
	codedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/data"
	codeservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// CodeValuesApiResource exposes the REST endpoints for code values.
//
// In Java this is a JAX-RS @Path resource with Spring @Component and Swagger
// annotations. Register the routes in your router as:
//
//	GET    /v1/codes/{codeId}/codevalues
//	GET    /v1/codes/{codeId}/codevalues/{codeValueId}
//	POST   /v1/codes/{codeId}/codevalues
//	PUT    /v1/codes/{codeId}/codevalues/{codeValueId}
//	DELETE /v1/codes/{codeId}/codevalues/{codeValueId}
//	GET    /v1/codes/name/{codeName}/codevalues
//	GET    /v1/codes/name/{codeName}/codevalues/{codeValueId}
//	POST   /v1/codes/name/{codeName}/codevalues
//	PUT    /v1/codes/name/{codeName}/codevalues/{codeValueId}
//	DELETE /v1/codes/name/{codeName}/codevalues/{codeValueId}
type CodeValuesApiResource struct {
	context                            PlatformSecurityContext
	readPlatformService                codeservice.CodeValueReadPlatformService
	codeReadPlatformService            codeservice.CodeReadPlatformService
	commandsSourceWritePlatformService commandsservice.PortfolioCommandSourceWritePlatformService
}

const codeValueResourceNameForPermissions = "CODEVALUE"

func NewCodeValuesApiResource(
	context PlatformSecurityContext,
	readPlatformService codeservice.CodeValueReadPlatformService,
	codeReadPlatformService codeservice.CodeReadPlatformService,
	commandsSourceWritePlatformService commandsservice.PortfolioCommandSourceWritePlatformService,
) *CodeValuesApiResource {
	return &CodeValuesApiResource{
		context:                            context,
		readPlatformService:                readPlatformService,
		codeReadPlatformService:            codeReadPlatformService,
		commandsSourceWritePlatformService: commandsSourceWritePlatformService,
	}
}

// RetrieveAllCodeValues handles GET /v1/codes/{codeId}/codevalues
func (r *CodeValuesApiResource) RetrieveAllCodeValues(uriInfo *URIInfo, codeID int64) ([]*codedata.CodeValueData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(codeValueResourceNameForPermissions); err != nil {
		return nil, err
	}

	return r.readPlatformService.RetrieveAllCodeValues(codeID)
}

// RetrieveCodeValue handles GET /v1/codes/{codeId}/codevalues/{codeValueId}
func (r *CodeValuesApiResource) RetrieveCodeValue(uriInfo *URIInfo, codeValueID, codeID int64) (*codedata.CodeValueData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(codeValueResourceNameForPermissions); err != nil {
		return nil, err
	}

	return r.readPlatformService.RetrieveCodeValue(codeValueID)
}

// CreateCodeValue handles POST /v1/codes/{codeId}/codevalues
func (r *CodeValuesApiResource) CreateCodeValue(codeID int64, apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	commandRequest := commandsservice.NewCommandWrapperBuilder().CreateCodeValue(codeID).WithJSON(apiRequestBodyAsJSON).Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// UpdateCodeValue handles PUT /v1/codes/{codeId}/codevalues/{codeValueId}
func (r *CodeValuesApiResource) UpdateCodeValue(codeID, codeValueID int64, apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	commandRequest := commandsservice.NewCommandWrapperBuilder().UpdateCodeValueByID(codeID, codeValueID).WithJSON(apiRequestBodyAsJSON).Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// DeleteCodeValue handles DELETE /v1/codes/{codeId}/codevalues/{codeValueId}
func (r *CodeValuesApiResource) DeleteCodeValue(codeID, codeValueID int64) (*data.CommandProcessingResult, error) {
	commandRequest := commandsservice.NewCommandWrapperBuilder().DeleteCodeValueByID(codeID, codeValueID).Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// RetrieveAllCodeValuesByCodeName handles GET /v1/codes/name/{codeName}/codevalues
func (r *CodeValuesApiResource) RetrieveAllCodeValuesByCodeName(uriInfo *URIInfo, codeName string) ([]*codedata.CodeValueData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(codeValueResourceNameForPermissions); err != nil {
		return nil, err
	}

	return r.readPlatformService.RetrieveAllCodeValuesByCodeName(codeName)
}

// RetrieveCodeValueByCodeName handles GET /v1/codes/name/{codeName}/codevalues/{codeValueId}
func (r *CodeValuesApiResource) RetrieveCodeValueByCodeName(uriInfo *URIInfo, codeName string, codeValueID int64) (*codedata.CodeValueData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(codeValueResourceNameForPermissions); err != nil {
		return nil, err
	}

	return r.readPlatformService.RetrieveCodeValueByCodeName(codeName, codeValueID)
}

// CreateCodeValueByCodeName handles POST /v1/codes/name/{codeName}/codevalues
func (r *CodeValuesApiResource) CreateCodeValueByCodeName(codeName string, apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	code, err := r.codeReadPlatformService.RetrieveCodeByName(codeName)
	if err != nil {
		return nil, err
	}
	codeID := int64(0)
	if code.ID != nil {
		codeID = *code.ID
	}
	commandRequest := commandsservice.NewCommandWrapperBuilder().CreateCodeValueByCodeName(codeID, codeName).WithJSON(apiRequestBodyAsJSON).Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// UpdateCodeValueByCodeName handles PUT /v1/codes/name/{codeName}/codevalues/{codeValueId}
func (r *CodeValuesApiResource) UpdateCodeValueByCodeName(codeName string, codeValueID int64, apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	code, err := r.codeReadPlatformService.RetrieveCodeByName(codeName)
	if err != nil {
		return nil, err
	}
	codeID := int64(0)
	if code.ID != nil {
		codeID = *code.ID
	}
	commandRequest := commandsservice.NewCommandWrapperBuilder().UpdateCodeValueByCodeName(codeName, codeID, codeValueID).WithJSON(apiRequestBodyAsJSON).Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// DeleteCodeValueByCodeName handles DELETE /v1/codes/name/{codeName}/codevalues/{codeValueId}
func (r *CodeValuesApiResource) DeleteCodeValueByCodeName(codeName string, codeValueID int64) (*data.CommandProcessingResult, error) {
	code, err := r.codeReadPlatformService.RetrieveCodeByName(codeName)
	if err != nil {
		return nil, err
	}
	codeID := int64(0)
	if code.ID != nil {
		codeID = *code.ID
	}
	commandRequest := commandsservice.NewCommandWrapperBuilder().DeleteCodeValueByCodeName(codeName, codeID, codeValueID).Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}
