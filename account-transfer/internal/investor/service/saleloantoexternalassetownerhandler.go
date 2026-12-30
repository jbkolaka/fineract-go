package service

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// SaleLoanToExternalAssetOwnerHandler handles the SALE command for LOAN.
type SaleLoanToExternalAssetOwnerHandler struct {
	externalAssetOwnersWriteService ExternalAssetOwnersWriteService
}

func NewSaleLoanToExternalAssetOwnerHandler(externalAssetOwnersWriteService ExternalAssetOwnersWriteService) *SaleLoanToExternalAssetOwnerHandler {
	return &SaleLoanToExternalAssetOwnerHandler{
		externalAssetOwnersWriteService: externalAssetOwnersWriteService,
	}
}

func (h *SaleLoanToExternalAssetOwnerHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "LOAN", Action: "SALE"}
}

func (h *SaleLoanToExternalAssetOwnerHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.externalAssetOwnersWriteService.SaleLoanByLoanID(command)
}
