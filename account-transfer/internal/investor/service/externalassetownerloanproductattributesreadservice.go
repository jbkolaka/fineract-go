package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
)

// ExternalAssetOwnerLoanProductAttributesReadService reads external asset owner
// loan product attributes.
type ExternalAssetOwnerLoanProductAttributesReadService interface {
	RetrieveExternalAssetOwnerLoanProductAttributesTemplate() ([]*investordata.ExternalTransferLoanProductAttributesTemplateData, error)

	RetrieveAllLoanProductAttributesByLoanProductID(loanProductID int64, attributeKey string) (*service.Page[*investordata.ExternalTransferLoanProductAttributesData], error)
}
