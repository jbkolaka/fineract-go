package service

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// IntermediarySaleToExternalAssetOwnerHandler handles the INTERMEDIARYSALE
// command for LOAN.
type IntermediarySaleToExternalAssetOwnerHandler struct {
	externalAssetOwnersWriteService ExternalAssetOwnersWriteService
}

func NewIntermediarySaleToExternalAssetOwnerHandler(externalAssetOwnersWriteService ExternalAssetOwnersWriteService) *IntermediarySaleToExternalAssetOwnerHandler {
	return &IntermediarySaleToExternalAssetOwnerHandler{
		externalAssetOwnersWriteService: externalAssetOwnersWriteService,
	}
}

func (h *IntermediarySaleToExternalAssetOwnerHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "LOAN", Action: "INTERMEDIARYSALE"}
}

func (h *IntermediarySaleToExternalAssetOwnerHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.externalAssetOwnersWriteService.IntermediarySaleLoanByLoanID(command)
}
