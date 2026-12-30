package domain

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// ExternalAssetOwnerTransferRepository is the repository for
// ExternalAssetOwnerTransfer.
type ExternalAssetOwnerTransferRepository interface {
	JpaRepository[*ExternalAssetOwnerTransfer, int64]
	JpaSpecificationExecutor[*ExternalAssetOwnerTransfer]

	FindAllByLoanID(loanID int64, pageable *service.PageRequest) (*service.Page[*ExternalAssetOwnerTransfer], error)
	FindAllByExternalLoanID(externalLoanID *domain.ExternalID, pageable *service.PageRequest) (*service.Page[*ExternalAssetOwnerTransfer], error)
	FindAllByExternalID(externalID *domain.ExternalID, pageable *service.PageRequest) (*service.Page[*ExternalAssetOwnerTransfer], error)
	FindActiveByLoanID(loanID int64) (*ExternalAssetOwnerTransfer, error)
	FindActiveOwnerByLoanID(loanID int64) (*ExternalAssetOwner, error)
	FindEffectiveTransfersOrderByIDDesc(loanID int64, effectiveDate time.Time) ([]*ExternalAssetOwnerTransfer, error)
	FindByExternalIDOrderByIDAsc(externalTransferID *domain.ExternalID, pageable *service.Pageable) ([]*ExternalAssetOwnerTransfer, error)
	FindOneByLoanIDAndOwnerAndStatusInAndEffectiveDateTo(loanID int64, owner *ExternalAssetOwner, statuses []investordata.ExternalTransferStatus, effectiveDateTo time.Time) (*ExternalAssetOwnerTransfer, error)
	FindAllByLoanIDAndStatusInAndEffectiveDateTo(loanID int64, statuses []investordata.ExternalTransferStatus, effectiveDateTo time.Time) ([]*ExternalAssetOwnerTransfer, error)
	FindAllForUpdateByLoanIDAndStatusInAndEffectiveDateTo(loanID int64, statuses []investordata.ExternalTransferStatus, effectiveDateTo time.Time) ([]*ExternalAssetOwnerTransfer, error)
	FindAllByLoanIDAndSettlementDateAndStatusInAndEffectiveDateToGreaterThanEqual(loanID int64, settlementDate time.Time, statuses []investordata.ExternalTransferStatus, effectiveDateTo time.Time) ([]*ExternalAssetOwnerTransfer, error)
	FindLastByExternalIDOrderByIDDesc(externalTransferID *domain.ExternalID) (*int64, error)
}
