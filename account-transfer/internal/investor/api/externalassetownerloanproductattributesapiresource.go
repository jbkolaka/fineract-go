package api

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
)

// ExternalAssetOwnerLoanProductAttributesApiResource exposes the REST endpoints
// for external asset owner loan product attributes.
//
// In Java this is a JAX-RS @Path resource with Spring @Component and Swagger
// annotations. In Go the routing and OpenAPI annotations are typically handled
// by your web framework (e.g. chi, gin, echo) and code generation; here the
// class is a plain struct whose methods are the handler logic. Register the
// routes in your router as:
//
//	GET    /v1/external-asset-owners/loan-product/template
//	POST   /v1/external-asset-owners/loan-product/{loanProductId}/attributes
//	GET    /v1/external-asset-owners/loan-product/{loanProductId}/attributes
//	PUT    /v1/external-asset-owners/loan-product/{loanProductId}/attributes/{id}
//	DELETE /v1/external-asset-owners/loan-product/{loanProductId}/attributes/{id}
//
// The @Conditional(InvestorModuleIsEnabledCondition.class) annotation is a
// Spring bean condition; in Go, gate route registration on your module-enabled
// config flag.
type ExternalAssetOwnerLoanProductAttributesApiResource struct {
	platformUserRightsContext                          securityservice.PlatformUserRightsContext
	commandsSourceWritePlatformService                 commandsservice.PortfolioCommandSourceWritePlatformService
	externalAssetOwnerLoanProductAttributesReadService investorservice.ExternalAssetOwnerLoanProductAttributesReadService
}

func NewExternalAssetOwnerLoanProductAttributesApiResource(
	platformUserRightsContext securityservice.PlatformUserRightsContext,
	commandsSourceWritePlatformService commandsservice.PortfolioCommandSourceWritePlatformService,
	externalAssetOwnerLoanProductAttributesReadService investorservice.ExternalAssetOwnerLoanProductAttributesReadService,
) *ExternalAssetOwnerLoanProductAttributesApiResource {
	return &ExternalAssetOwnerLoanProductAttributesApiResource{
		platformUserRightsContext:                          platformUserRightsContext,
		commandsSourceWritePlatformService:                 commandsSourceWritePlatformService,
		externalAssetOwnerLoanProductAttributesReadService: externalAssetOwnerLoanProductAttributesReadService,
	}
}

// GetExternalAssetOwnerLoanProductAttributesTemplate handles
// GET /v1/external-asset-owners/loan-product/template
func (r *ExternalAssetOwnerLoanProductAttributesApiResource) GetExternalAssetOwnerLoanProductAttributesTemplate() ([]*investordata.ExternalTransferLoanProductAttributesTemplateData, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	return r.externalAssetOwnerLoanProductAttributesReadService.RetrieveExternalAssetOwnerLoanProductAttributesTemplate()
}

// PostExternalAssetOwnerLoanProductAttribute handles
// POST /v1/external-asset-owners/loan-product/{loanProductId}/attributes
func (r *ExternalAssetOwnerLoanProductAttributesApiResource) PostExternalAssetOwnerLoanProductAttribute(
	loanProductID int64, apiRequestBodyAsJSON string,
) (*data.CommandProcessingResult, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	builder := commandsservice.NewCommandWrapperBuilder().WithJSON(apiRequestBodyAsJSON)
	request := builder.CreateExternalAssetOwnerLoanProductAttribute(loanProductID).Build()
	return r.commandsSourceWritePlatformService.LogCommandSource(request)
}

// GetExternalAssetOwnerLoanProductAttributes handles
// GET /v1/external-asset-owners/loan-product/{loanProductId}/attributes
func (r *ExternalAssetOwnerLoanProductAttributesApiResource) GetExternalAssetOwnerLoanProductAttributes(
	uriInfo *URIInfo, loanProductID int64, attributeKey string,
) (*data.Page[*investordata.ExternalTransferLoanProductAttributesData], error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	return r.externalAssetOwnerLoanProductAttributesReadService.RetrieveAllLoanProductAttributesByLoanProductID(loanProductID, attributeKey)
}

// UpdateLoanProductAttribute handles
// PUT /v1/external-asset-owners/loan-product/{loanProductId}/attributes/{id}
func (r *ExternalAssetOwnerLoanProductAttributesApiResource) UpdateLoanProductAttribute(
	loanProductID int64, attributeID int64, apiRequestBodyAsJSON string,
) (*data.CommandProcessingResult, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	builder := commandsservice.NewCommandWrapperBuilder().WithJSON(apiRequestBodyAsJSON)
	request := builder.UpdateExternalAssetOwnerLoanProductAttribute(loanProductID, attributeID).Build()
	return r.commandsSourceWritePlatformService.LogCommandSource(request)
}

// DeleteLoanProductAttribute handles
// DELETE /v1/external-asset-owners/loan-product/{loanProductId}/attributes/{id}
func (r *ExternalAssetOwnerLoanProductAttributesApiResource) DeleteLoanProductAttribute(
	loanProductID int64, attributeID int64,
) (*data.CommandProcessingResult, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	builder := commandsservice.NewCommandWrapperBuilder()
	request := builder.DeleteExternalAssetOwnerLoanProductAttribute(loanProductID, attributeID).Build()
	return r.commandsSourceWritePlatformService.LogCommandSource(request)
}
