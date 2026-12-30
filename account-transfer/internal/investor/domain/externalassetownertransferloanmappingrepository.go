package domain

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// ExternalAssetOwnerTransferLoanMappingRepository is the repository for
// ExternalAssetOwnerTransferLoanMapping.
type ExternalAssetOwnerTransferLoanMappingRepository interface {
	JpaRepository[*ExternalAssetOwnerTransferLoanMapping, int64]
	JpaSpecificationExecutor[*ExternalAssetOwnerTransferLoanMapping]

	DeleteByLoanIDAndOwnerTransfer(loanID int64, externalAssetOwnerTransfer *ExternalAssetOwnerTransfer) error
	FindByLoanID(loanID int64) (*ExternalAssetOwnerTransferLoanMapping, error)
	FindByLoanExternalID(externalLoanID *domain.ExternalID) (*ExternalAssetOwnerTransferLoanMapping, error)
	FindByTransferExternalID(externalTransferID *domain.ExternalID) (*ExternalAssetOwnerTransferLoanMapping, error)
}
