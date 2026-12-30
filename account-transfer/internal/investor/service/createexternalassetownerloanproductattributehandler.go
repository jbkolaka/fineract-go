package service

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// CreateExternalAssetOwnerLoanProductAttributeHandler handles the CREATE command
// for EXTERNAL_ASSET_OWNER_LOAN_PRODUCT_ATTRIBUTE.
type CreateExternalAssetOwnerLoanProductAttributeHandler struct {
	externalAssetOwnerLoanProductAttributesWriteService ExternalAssetOwnerLoanProductAttributesWriteService
}

func NewCreateExternalAssetOwnerLoanProductAttributeHandler(
	externalAssetOwnerLoanProductAttributesWriteService ExternalAssetOwnerLoanProductAttributesWriteService,
) *CreateExternalAssetOwnerLoanProductAttributeHandler {
	return &CreateExternalAssetOwnerLoanProductAttributeHandler{
		externalAssetOwnerLoanProductAttributesWriteService: externalAssetOwnerLoanProductAttributesWriteService,
	}
}

func (h *CreateExternalAssetOwnerLoanProductAttributeHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "EXTERNAL_ASSET_OWNER_LOAN_PRODUCT_ATTRIBUTE", Action: "CREATE"}
}

func (h *CreateExternalAssetOwnerLoanProductAttributeHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.externalAssetOwnerLoanProductAttributesWriteService.CreateExternalAssetOwnerLoanProductAttribute(command)
}
