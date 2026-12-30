package service

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// CancelLoanFromExternalAssetOwnerHandler handles the CANCEL command for
// ASSET_OWNER_TRANSACTION.
type CancelLoanFromExternalAssetOwnerHandler struct {
	externalAssetOwnersWriteService ExternalAssetOwnersWriteService
}

func NewCancelLoanFromExternalAssetOwnerHandler(externalAssetOwnersWriteService ExternalAssetOwnersWriteService) *CancelLoanFromExternalAssetOwnerHandler {
	return &CancelLoanFromExternalAssetOwnerHandler{
		externalAssetOwnersWriteService: externalAssetOwnersWriteService,
	}
}

func (h *CancelLoanFromExternalAssetOwnerHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "ASSET_OWNER_TRANSACTION", Action: "CANCEL"}
}

func (h *CancelLoanFromExternalAssetOwnerHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.externalAssetOwnersWriteService.CancelTransactionByID(command)
}
