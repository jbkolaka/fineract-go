package domain

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// ExternalAssetOwner represents an external asset owner.
type ExternalAssetOwner struct {
	domain.AbstractAuditableWithUTCDateTimeCustom

	ExternalID *domain.ExternalID
}

func NewExternalAssetOwner() *ExternalAssetOwner {
	return &ExternalAssetOwner{}
}
