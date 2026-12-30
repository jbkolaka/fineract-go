package service

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// UpdateExternalAssetOwnerLoanAttributeHandler handles the UPDATE command for
// EXTERNAL_ASSET_OWNER_LOAN_ATTRIBUTE.
type UpdateExternalAssetOwnerLoanAttributeHandler struct {
	externalAssetOwnerLoanAttributesWriteService ExternalAssetOwnerLoanAttributesWriteService
}

func NewUpdateExternalAssetOwnerLoanAttributeHandler(externalAssetOwnerLoanAttributesWriteService ExternalAssetOwnerLoanAttributesWriteService) *UpdateExternalAssetOwnerLoanAttributeHandler {
	return &UpdateExternalAssetOwnerLoanAttributeHandler{
		externalAssetOwnerLoanAttributesWriteService: externalAssetOwnerLoanAttributesWriteService,
	}
}

func (h *UpdateExternalAssetOwnerLoanAttributeHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "EXTERNAL_ASSET_OWNER_LOAN_ATTRIBUTE", Action: "UPDATE"}
}

func (h *UpdateExternalAssetOwnerLoanAttributeHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.externalAssetOwnerLoanAttributesWriteService.UpdateLoanAttribute(command)
}
