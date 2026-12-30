package domain

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// ExternalAssetOwnerLoanAttributeSnapshot holds a snapshot of loan-level
// external asset owner attributes for a loan.
type ExternalAssetOwnerLoanAttributeSnapshot struct {
	domain.AbstractAuditableWithUTCDateTimeCustom

	LoanID                       int64
	ExternalAssetOwnerTransferID int64
	Attributes                   []*ExternalAssetOwnerLoanAttributes
}

func NewExternalAssetOwnerLoanAttributeSnapshot(loanID, externalAssetOwnerTransferID int64) *ExternalAssetOwnerLoanAttributeSnapshot {
	return &ExternalAssetOwnerLoanAttributeSnapshot{
		LoanID:                       loanID,
		ExternalAssetOwnerTransferID: externalAssetOwnerTransferID,
		Attributes:                   make([]*ExternalAssetOwnerLoanAttributes, 0),
	}
}

func (s *ExternalAssetOwnerLoanAttributeSnapshot) PutAttribute(attributeKey, attributeValue string) {
	for _, attribute := range s.Attributes {
		if attribute.AttributeKey == attributeKey {
			attribute.AttributeValue = attributeValue
			return
		}
	}
	s.Attributes = append(s.Attributes, NewExternalAssetOwnerLoanAttributes(s, attributeKey, attributeValue))
}
