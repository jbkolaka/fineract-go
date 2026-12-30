package service

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
)

// UpdateExternalAssetOwnerLoanProductAttributeHandler handles the UPDATE command
// for EXTERNAL_ASSET_OWNER_LOAN_PRODUCT_ATTRIBUTE.
type UpdateExternalAssetOwnerLoanProductAttributeHandler struct {
	fromAPIJSONHelper                                   *serialization.FromJSONHelper
	externalAssetOwnerLoanProductAttributesWriteService ExternalAssetOwnerLoanProductAttributesWriteService
}

func NewUpdateExternalAssetOwnerLoanProductAttributeHandler(
	fromAPIJSONHelper *serialization.FromJSONHelper,
	externalAssetOwnerLoanProductAttributesWriteService ExternalAssetOwnerLoanProductAttributesWriteService,
) *UpdateExternalAssetOwnerLoanProductAttributeHandler {
	return &UpdateExternalAssetOwnerLoanProductAttributeHandler{
		fromAPIJSONHelper: fromAPIJSONHelper,
		externalAssetOwnerLoanProductAttributesWriteService: externalAssetOwnerLoanProductAttributesWriteService,
	}
}

func (h *UpdateExternalAssetOwnerLoanProductAttributeHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "EXTERNAL_ASSET_OWNER_LOAN_PRODUCT_ATTRIBUTE", Action: "UPDATE"}
}

func (h *UpdateExternalAssetOwnerLoanProductAttributeHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	json, err := h.fromAPIJSONHelper.Parse(command.JSON())
	if err != nil {
		return nil, err
	}
	attributeKey := h.fromAPIJSONHelper.ExtractStringNamed(investordata.AttributeKey, json)
	attributeValue := h.fromAPIJSONHelper.ExtractStringNamed(investordata.AttributeValue, json)
	return h.externalAssetOwnerLoanProductAttributesWriteService.UpdateExternalAssetOwnerLoanProductAttribute(command, attributeKey, attributeValue)
}
