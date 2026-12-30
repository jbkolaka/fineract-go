package service

import (
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
)

// ExternalAssetOwnerLoanProductAttributesMapper maps
// ExternalAssetOwnerLoanProductAttributes to
// ExternalTransferLoanProductAttributesData.
type ExternalAssetOwnerLoanProductAttributesMapper struct{}

func NewExternalAssetOwnerLoanProductAttributesMapper() *ExternalAssetOwnerLoanProductAttributesMapper {
	return &ExternalAssetOwnerLoanProductAttributesMapper{}
}

// MapLoanProductAttributes maps attributes to data, with the source "id"
// mapped to the target "attributeId" field.
func (m *ExternalAssetOwnerLoanProductAttributesMapper) MapLoanProductAttributes(attributes *investordomain.ExternalAssetOwnerLoanProductAttributes) *investordata.ExternalTransferLoanProductAttributesData {
	if attributes == nil {
		return nil
	}
	return &investordata.ExternalTransferLoanProductAttributesData{
		AttributeID:    attributes.ID,
		LoanProductID:  attributes.LoanProductID,
		AttributeKey:   attributes.AttributeKey,
		AttributeValue: attributes.AttributeValue,
	}
}
