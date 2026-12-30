package service

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// CancelTransactionFromExternalAssetOwnerHandler handles the CANCEL command for LOAN.
type CancelTransactionFromExternalAssetOwnerHandler struct {
	externalAssetOwnersWriteService ExternalAssetOwnersWriteService
}

func NewCancelTransactionFromExternalAssetOwnerHandler(externalAssetOwnersWriteService ExternalAssetOwnersWriteService) *CancelTransactionFromExternalAssetOwnerHandler {
	return &CancelTransactionFromExternalAssetOwnerHandler{
		externalAssetOwnersWriteService: externalAssetOwnersWriteService,
	}
}

func (h *CancelTransactionFromExternalAssetOwnerHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "LOAN", Action: "CANCEL"}
}

func (h *CancelTransactionFromExternalAssetOwnerHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.externalAssetOwnersWriteService.CancelTransactionByID(command)
}
