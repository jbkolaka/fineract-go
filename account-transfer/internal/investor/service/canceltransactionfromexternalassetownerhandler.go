package service

import (
	"github.com/jbkolaka/fineract-go/batch-cob/pkg/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/data"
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
