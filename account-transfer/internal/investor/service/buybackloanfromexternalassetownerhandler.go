package service

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// BuybackLoanFromExternalAssetOwnerHandler handles the BUYBACK command for LOAN.
type BuybackLoanFromExternalAssetOwnerHandler struct {
	externalAssetOwnersWriteService ExternalAssetOwnersWriteService
}

func NewBuybackLoanFromExternalAssetOwnerHandler(externalAssetOwnersWriteService ExternalAssetOwnersWriteService) *BuybackLoanFromExternalAssetOwnerHandler {
	return &BuybackLoanFromExternalAssetOwnerHandler{
		externalAssetOwnersWriteService: externalAssetOwnersWriteService,
	}
}

func (h *BuybackLoanFromExternalAssetOwnerHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "LOAN", Action: "BUYBACK"}
}

func (h *BuybackLoanFromExternalAssetOwnerHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.externalAssetOwnersWriteService.BuybackLoanByLoanID(command)
}
