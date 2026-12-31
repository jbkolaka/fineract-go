package domain

import (
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/domain"
)

// ExternalAssetOwnerTransferLoanMapping maps a loan to a transfer.
type ExternalAssetOwnerTransferLoanMapping struct {
	domain.AbstractAuditableWithUTCDateTimeCustom

	LoanID        int64
	OwnerTransfer *ExternalAssetOwnerTransfer
}

func NewExternalAssetOwnerTransferLoanMapping() *ExternalAssetOwnerTransferLoanMapping {
	return &ExternalAssetOwnerTransferLoanMapping{}
}
