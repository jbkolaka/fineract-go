package domain

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// ExternalAssetOwnerLoanProductAttributes is a loan product level external
// asset owner attribute configuration.
type ExternalAssetOwnerLoanProductAttributes struct {
	domain.AbstractAuditableWithUTCDateTimeCustom

	LoanProductID  int64
	AttributeKey   string
	AttributeValue string
}

func NewExternalAssetOwnerLoanProductAttributes() *ExternalAssetOwnerLoanProductAttributes {
	return &ExternalAssetOwnerLoanProductAttributes{}
}
