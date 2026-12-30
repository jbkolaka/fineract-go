package domain

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// ExternalAssetOwnerRepository is the repository for ExternalAssetOwner.
type ExternalAssetOwnerRepository interface {
	JpaRepository[*ExternalAssetOwner, int64]
	JpaSpecificationExecutor[*ExternalAssetOwner]

	FindByExternalID(externalID *domain.ExternalID) (*ExternalAssetOwner, error)
	FindIDByExternalID(externalID *domain.ExternalID) (*int64, error)
}
