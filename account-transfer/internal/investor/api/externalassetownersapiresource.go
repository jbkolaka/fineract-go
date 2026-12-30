package api

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/batch/command"
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/domain"
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/identity-access/internal/infrastructure/security/service"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/api/search"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data/request"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service/search/domain"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/service"
)

const (
	commandParam = "command"

	loanAttributesGetDescription = "Retrieves the copy of the external asset owner loan product attributes " +
		"taken when COB executes the loan's first sale. From then on the copy decides the loan's external asset owner behaviour for the " +
		"rest of its life, including resales, buybacks and later sales: attributes the loan product gains, changes or loses later do not " +
		"affect it. An attribute that was not configured on the loan product when the copy was taken is not in the copy, and its default " +
		"behaviour applies. SETTLEMENT_MODEL in the copy is the settlement model the sale was initiated under, even if the loan product " +
		"changed before the sale was executed. copiedFromTransferId is the id of the sale request (the pending transfer) whose execution " +
		"created the copy. A loan without a copy follows its loan product attributes and is returned with hasLoanLevelCopy=false and no " +
		"attributes. There is no backfill: loans sold before the loan-level copy was introduced have no copy, keep following their " +
		"loan product attributes, and get a copy, taken from the loan product attributes at that moment, the next time COB executes a sale of the loan."
)

// commandHandlerRegistry maps a command query value to a CommandWrapper builder.
// Java uses CommandHandlerRegistry<String, Long, String, CommandWrapper> with
// Map.of(...) lambdas; in Go this is a map of string -> builder func.
var commandHandlerRegistry = map[string]func(id *int64, json *string) *commanddomain.CommandWrapper{
	commandutil.CancelCommandValue: func(id *int64, json *string) *commanddomain.CommandWrapper {
		return commandsservice.NewCommandWrapperBuilder().CancelTransactionByIDToExternalAssetOwner(*id).Build()
	},
	commandutil.IntermediarySaleCommandValue: func(id *int64, json *string) *commanddomain.CommandWrapper {
		return commandsservice.NewCommandWrapperBuilder().WithJSON(*json).IntermediarySaleLoanToExternalAssetOwner(*id).Build()
	},
	commandutil.SaleCommandValue: func(id *int64, json *string) *commanddomain.CommandWrapper {
		return commandsservice.NewCommandWrapperBuilder().WithJSON(*json).SaleLoanToExternalAssetOwner(*id).Build()
	},
	commandutil.BuyBackCommandValue: func(id *int64, json *string) *commanddomain.CommandWrapper {
		return commandsservice.NewCommandWrapperBuilder().WithJSON(*json).BuybackLoanToExternalAssetOwner(*id).Build()
	},
	commandutil.CreateCommandValue: func(id *int64, json *string) *commanddomain.CommandWrapper {
		return commandsservice.NewCommandWrapperBuilder().WithJSON(*json).CreateExternalAssetOwner().Build()
	},
}

// ExternalAssetOwnersApiResource exposes the REST endpoints for external asset owners.
//
// In Java this is a JAX-RS @Path resource with Spring @Component and Swagger
// annotations. Register the routes in your router as:
//
//	POST   /v1/external-asset-owners/transfers/loans/{loanId}
//	POST   /v1/external-asset-owners/transfers/loans/external-id/{loanExternalId}
//	POST   /v1/external-asset-owners/transfers/{id}
//	POST   /v1/external-asset-owners/transfers/external-id/{externalId}
//	GET    /v1/external-asset-owners/transfers
//	GET    /v1/external-asset-owners/transfers/active-transfer
//	GET    /v1/external-asset-owners/transfers/{transferId}/journal-entries
//	GET    /v1/external-asset-owners/owners/external-id/{ownerExternalId}/journal-entries
//	GET    /v1/external-asset-owners/loans/{loanId}/attributes
//	GET    /v1/external-asset-owners/loans/external-id/{loanExternalId}/attributes
//	PUT    /v1/external-asset-owners/loans/{loanId}/attributes
//	POST   /v1/external-asset-owners/search
//	POST   /v1/external-asset-owners
//	GET    /v1/external-asset-owners
//
// The @Conditional(InvestorModuleIsEnabledCondition.class) annotation gates
// route registration on your module-enabled config flag.
type ExternalAssetOwnersApiResource struct {
	platformUserRightsContext                   securityservice.PlatformUserRightsContext
	externalAssetOwnersReadService              investorservice.ExternalAssetOwnersReadService
	postAPIJSONSerializerService                *serialization.DefaultToAPIJSONSerializer[string]
	commandsSourceWritePlatformService          commandsservice.PortfolioCommandSourceWritePlatformService
	loanReadPlatformService                     loanservice.LoanReadPlatformServiceCommon
	delegate                                    *search.ExternalAssetOwnersSearchApiDelegate
	externalAssetOwnerLoanAttributesReadService investorservice.ExternalAssetOwnerLoanAttributesReadService
}

func NewExternalAssetOwnersApiResource(
	platformUserRightsContext securityservice.PlatformUserRightsContext,
	externalAssetOwnersReadService investorservice.ExternalAssetOwnersReadService,
	postAPIJSONSerializerService *serialization.DefaultToAPIJSONSerializer[string],
	commandsSourceWritePlatformService commandsservice.PortfolioCommandSourceWritePlatformService,
	loanReadPlatformService loanservice.LoanReadPlatformServiceCommon,
	delegate *search.ExternalAssetOwnersSearchApiDelegate,
	externalAssetOwnerLoanAttributesReadService investorservice.ExternalAssetOwnerLoanAttributesReadService,
) *ExternalAssetOwnersApiResource {
	return &ExternalAssetOwnersApiResource{
		platformUserRightsContext:                   platformUserRightsContext,
		externalAssetOwnersReadService:              externalAssetOwnersReadService,
		postAPIJSONSerializerService:                postAPIJSONSerializerService,
		commandsSourceWritePlatformService:          commandsSourceWritePlatformService,
		loanReadPlatformService:                     loanReadPlatformService,
		delegate:                                    delegate,
		externalAssetOwnerLoanAttributesReadService: externalAssetOwnerLoanAttributesReadService,
	}
}

// TransferRequestWithLoanID handles POST /v1/external-asset-owners/transfers/loans/{loanId}
func (r *ExternalAssetOwnersApiResource) TransferRequestWithLoanID(loanID int64, assetOwnerReq *request.ExternalAssetOwnerRequest, commandParam string) (*data.CommandProcessingResult, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	serializedAssetRequest, err := r.postAPIJSONSerializerService.Serialize(assetOwnerReq)
	if err != nil {
		return nil, err
	}
	commandRequest, err := executeCommand(commandParam, &loanID, &serializedAssetRequest)
	if err != nil {
		return nil, err
	}
	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// TransferRequestWithLoanExternalID handles POST /v1/external-asset-owners/transfers/loans/external-id/{loanExternalId}
func (r *ExternalAssetOwnersApiResource) TransferRequestWithLoanExternalID(externalLoanID string, assetOwnerReq *request.ExternalAssetOwnerRequest, commandParam string) (*data.CommandProcessingResult, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	loanID, err := r.loanReadPlatformService.GetLoanIDByLoanExternalID(externalLoanID)
	if err != nil {
		return nil, err
	}
	serializedAssetRequest, err := r.postAPIJSONSerializerService.Serialize(assetOwnerReq)
	if err != nil {
		return nil, err
	}
	commandRequest, err := executeCommand(commandParam, &loanID, &serializedAssetRequest)
	if err != nil {
		return nil, err
	}
	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// TransferRequestWithID handles POST /v1/external-asset-owners/transfers/{id}
func (r *ExternalAssetOwnersApiResource) TransferRequestWithID(id int64, commandParam string) (*data.CommandProcessingResult, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	commandRequest, err := executeCommand(commandParam, &id, nil)
	if err != nil {
		return nil, err
	}
	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// TransferRequestWithIDByExternalID handles POST /v1/external-asset-owners/transfers/external-id/{externalId}
func (r *ExternalAssetOwnersApiResource) TransferRequestWithIDByExternalID(externalID string, commandParam string) (*data.CommandProcessingResult, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	id, err := r.externalAssetOwnersReadService.RetrieveLastTransferIDByExternalID(coredomain.NewExternalID(externalID))
	if err != nil {
		return nil, err
	}
	commandRequest, err := executeCommand(commandParam, &id, nil)
	if err != nil {
		return nil, err
	}
	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// GetTransfers handles GET /v1/external-asset-owners/transfers
func (r *ExternalAssetOwnersApiResource) GetTransfers(transferExternalID string, loanID *int64, loanExternalID string, offset, limit *int) (*data.Page[*investordata.ExternalTransferData], error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	return r.externalAssetOwnersReadService.RetrieveTransferData(loanID, loanExternalID, transferExternalID, offset, coreservice.PageLimit(limit))
}

// GetActiveTransfer handles GET /v1/external-asset-owners/transfers/active-transfer
func (r *ExternalAssetOwnersApiResource) GetActiveTransfer(transferExternalID string, loanID *int64, loanExternalID string) (*investordata.ExternalTransferData, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	return r.externalAssetOwnersReadService.RetrieveActiveTransferData(loanID, loanExternalID, transferExternalID)
}

// GetJournalEntriesOfTransfer handles GET /v1/external-asset-owners/transfers/{transferId}/journal-entries
func (r *ExternalAssetOwnersApiResource) GetJournalEntriesOfTransfer(transferID int64, offset, limit *int) (*investordata.ExternalOwnerTransferJournalEntryData, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	return r.externalAssetOwnersReadService.RetrieveJournalEntriesOfTransfer(transferID, offset, coreservice.PageLimit(limit))
}

// GetJournalEntriesOfOwner handles GET /v1/external-asset-owners/owners/external-id/{ownerExternalId}/journal-entries
func (r *ExternalAssetOwnersApiResource) GetJournalEntriesOfOwner(ownerExternalID string, offset, limit *int) (*investordata.ExternalOwnerJournalEntryData, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	return r.externalAssetOwnersReadService.RetrieveJournalEntriesOfOwner(ownerExternalID, offset, coreservice.PageLimit(limit))
}

// RetrieveLoanAttributes handles GET /v1/external-asset-owners/loans/{loanId}/attributes
func (r *ExternalAssetOwnersApiResource) RetrieveLoanAttributes(loanID int64) (*investordata.ExternalAssetOwnerLoanAttributesData, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	return r.externalAssetOwnerLoanAttributesReadService.RetrieveLoanAttributes(loanID)
}

// RetrieveLoanAttributesByLoanExternalID handles GET /v1/external-asset-owners/loans/external-id/{loanExternalId}/attributes
func (r *ExternalAssetOwnersApiResource) RetrieveLoanAttributesByLoanExternalID(loanExternalID string) (*investordata.ExternalAssetOwnerLoanAttributesData, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	loanID, err := r.loanReadPlatformService.GetLoanIDByLoanExternalID(loanExternalID)
	if err != nil {
		return nil, err
	}
	return r.externalAssetOwnerLoanAttributesReadService.RetrieveLoanAttributes(loanID)
}

// UpdateLoanAttribute handles PUT /v1/external-asset-owners/loans/{loanId}/attributes
func (r *ExternalAssetOwnersApiResource) UpdateLoanAttribute(loanID int64, apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	commandRequest := commandsservice.NewCommandWrapperBuilder().WithJSON(apiRequestBodyAsJSON).
		UpdateExternalAssetOwnerLoanAttribute(loanID).Build()
	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// SearchInvestorData handles POST /v1/external-asset-owners/search
func (r *ExternalAssetOwnersApiResource) SearchInvestorData(request coreservice.PagedRequest[searchdomain.ExternalAssetOwnerSearchRequest]) (*coreservice.Page[*investordata.ExternalTransferData], error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	return r.delegate.SearchInvestorData(request)
}

// CreateExternalAssetOwner handles POST /v1/external-asset-owners
func (r *ExternalAssetOwnersApiResource) CreateExternalAssetOwner(apiRequestBodyAsJSON string) (*data.CommandProcessingResult, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	commandRequest, err := executeCommand(commandutil.CreateCommandValue, nil, &apiRequestBodyAsJSON)
	if err != nil {
		return nil, err
	}
	return r.commandsSourceWritePlatformService.LogCommandSource(commandRequest)
}

// RetrieveExternalAssetOwners handles GET /v1/external-asset-owners
func (r *ExternalAssetOwnersApiResource) RetrieveExternalAssetOwners() ([]*investordata.ExternalTransferOwnerData, error) {
	if err := r.platformUserRightsContext.IsAuthenticated(); err != nil {
		return nil, err
	}
	return r.externalAssetOwnersReadService.RetrieveAllExternalOwners()
}

// executeCommand runs the command handler registry for the given command param,
// returning an UnrecognizedQueryParamException equivalent if the command is
// unknown. It mirrors the Java COMMAND_HANDLER_REGISTRY.execute(...) call which
// takes the unrecognized-query-param exception as the fallback.
func executeCommand(commandParam string, id *int64, json *string) (*commanddomain.CommandWrapper, error) {
	builder, ok := commandHandlerRegistry[commandParam]
	if !ok {
		return nil, exception.NewUnrecognizedQueryParamException(commandParam, commandParam)
	}
	return builder(id, json), nil
}
