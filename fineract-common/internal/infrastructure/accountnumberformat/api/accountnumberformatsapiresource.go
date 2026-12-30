package accountnumberformat

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/domain"
	commandsservice "github.com/jbkolaka/fineract-go/batch-cob/internal/commands/service"
	investordata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/data"
	accountnumberformatdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/domain"
	accountnumberformatservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
	securityservice "github.com/jbkolaka/fineract-go/identity-access/internal/infrastructure/security/service"
)

// AccountNumberFormatsApiResource exposes the REST endpoints for account number
// formats.
//
// In Java this is a JAX-RS @Path resource with Spring @Component and Swagger
// annotations. Register the routes in your router as:
//
//	GET    {resourceRelativeURL}/template
//	GET    {resourceRelativeURL}
//	GET    {resourceRelativeURL}/{accountNumberFormatId}
//	POST   {resourceRelativeURL}
//	PUT    {resourceRelativeURL}/{accountNumberFormatId}
//	DELETE {resourceRelativeURL}/{accountNumberFormatId}
type AccountNumberFormatsApiResource struct {
	context                                securityservice.PlatformSecurityContext
	accountNumberFormatReadPlatformService AccountNumberFormatReadPlatformService
	apiRequestParameterHelper              *api.ApiRequestParameterHelper
	commandsSourceWritePlatformService     commandsservice.PortfolioCommandSourceWritePlatformService
}

func NewAccountNumberFormatsApiResource(
	context securityservice.PlatformSecurityContext,
	accountNumberFormatReadPlatformService AccountNumberFormatReadPlatformService,
	apiRequestParameterHelper *api.ApiRequestParameterHelper,
	commandsSourceWritePlatformService commandsservice.PortfolioCommandSourceWritePlatformService,
) *AccountNumberFormatsApiResource {
	return &AccountNumberFormatsApiResource{
		context:                                context,
		accountNumberFormatReadPlatformService: accountNumberFormatReadPlatformService,
		apiRequestParameterHelper:              apiRequestParameterHelper,
		commandsSourceWritePlatformService:     commandsSourceWritePlatformService,
	}
}

// RetrieveTemplate handles GET {resourceRelativeURL}/template
func (r *AccountNumberFormatsApiResource) RetrieveTemplate(uriInfo *URIInfo) (*investordata.AccountNumberFormatData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(accountnumberformatservice.EntityName); err != nil {
		return nil, err
	}

	var accountType *accountnumberformatdomain.EntityAccountType
	return r.accountNumberFormatReadPlatformService.RetrieveTemplate(accountType)
}

// RetrieveAll handles GET {resourceRelativeURL}
func (r *AccountNumberFormatsApiResource) RetrieveAll(uriInfo *URIInfo) ([]*investordata.AccountNumberFormatData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(accountnumberformatservice.EntityName); err != nil {
		return nil, err
	}

	return r.accountNumberFormatReadPlatformService.GetAllAccountNumberFormats()
}

// RetrieveOne handles GET {resourceRelativeURL}/{accountNumberFormatId}
func (r *AccountNumberFormatsApiResource) RetrieveOne(uriInfo *URIInfo, accountNumberFormatID int64) (*investordata.AccountNumberFormatData, error) {
	if err := r.context.AuthenticatedUser().ValidateHasReadPermission(accountnumberformatservice.EntityName); err != nil {
		return nil, err
	}

	settings := r.apiRequestParameterHelper.Process(uriInfo.QueryParameters())

	accountNumberFormatData, err := r.accountNumberFormatReadPlatformService.GetAccountNumberFormat(accountNumberFormatID)
	if err != nil {
		return nil, err
	}
	if settings.IsTemplate() {
		templateData, err := r.accountNumberFormatReadPlatformService.RetrieveTemplate(
			accountnumberformatdomain.EntityAccountTypeFromInt(int(accountNumberFormatData.AccountType.ID())))
		if err != nil {
			return nil, err
		}
		accountNumberFormatData.TemplateOnTop(templateData.AccountTypeOptions, templateData.PrefixTypeOptions)
	}

	return accountNumberFormatData, nil
}

// Create handles POST {resourceRelativeURL}
func (r *AccountNumberFormatsApiResource) Create(apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	commandRequest := commandsservice.NewCommandWrapperBuilder().
		CreateAccountNumberFormat().
		WithJSON(apiRequestBodyAsJSON).
		Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// Update handles PUT {resourceRelativeURL}/{accountNumberFormatId}
func (r *AccountNumberFormatsApiResource) Update(accountNumberFormatID int64, apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	commandRequest := commandsservice.NewCommandWrapperBuilder().
		UpdateAccountNumberFormat(accountNumberFormatID).
		WithJSON(apiRequestBodyAsJSON).
		Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// Delete handles DELETE {resourceRelativeURL}/{accountNumberFormatId}
func (r *AccountNumberFormatsApiResource) Delete(accountNumberFormatID int64) (*data.CommandProcessingResult, error) {
	commandRequest := commandsservice.NewCommandWrapperBuilder().
		DeleteAccountNumberFormat(accountNumberFormatID).
		Build()

	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}
