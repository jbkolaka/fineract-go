package domain

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// ExternalAssetOwnerLoanAttributes is a single key/value attribute in a
// loan-level attribute snapshot.
type ExternalAssetOwnerLoanAttributes struct {
	domain.AbstractAuditableWithUTCDateTimeCustom

	Snapshot       *ExternalAssetOwnerLoanAttributeSnapshot
	AttributeKey   string
	AttributeValue string
}

func NewExternalAssetOwnerLoanAttributes(snapshot *ExternalAssetOwnerLoanAttributeSnapshot, attributeKey, attributeValue string) *ExternalAssetOwnerLoanAttributes {
	return &ExternalAssetOwnerLoanAttributes{
		Snapshot:       snapshot,
		AttributeKey:   attributeKey,
		AttributeValue: attributeValue,
	}
}
