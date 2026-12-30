package service

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// DeleteExternalAssetOwnerLoanProductAttributeHandler handles the DELETE command
// for EXTERNAL_ASSET_OWNER_LOAN_PRODUCT_ATTRIBUTE.
type DeleteExternalAssetOwnerLoanProductAttributeHandler struct {
	externalAssetOwnerLoanProductAttributesWriteService ExternalAssetOwnerLoanProductAttributesWriteService
}

func NewDeleteExternalAssetOwnerLoanProductAttributeHandler(
	externalAssetOwnerLoanProductAttributesWriteService ExternalAssetOwnerLoanProductAttributesWriteService,
) *DeleteExternalAssetOwnerLoanProductAttributeHandler {
	return &DeleteExternalAssetOwnerLoanProductAttributeHandler{
		externalAssetOwnerLoanProductAttributesWriteService: externalAssetOwnerLoanProductAttributesWriteService,
	}
}

func (h *DeleteExternalAssetOwnerLoanProductAttributeHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "EXTERNAL_ASSET_OWNER_LOAN_PRODUCT_ATTRIBUTE", Action: "DELETE"}
}

func (h *DeleteExternalAssetOwnerLoanProductAttributeHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.externalAssetOwnerLoanProductAttributesWriteService.DeleteExternalAssetOwnerLoanProductAttribute(command)
}
