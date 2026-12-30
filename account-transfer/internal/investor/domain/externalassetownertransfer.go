package domain

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// ExternalAssetOwnerTransfer represents an external asset owner transfer.
type ExternalAssetOwnerTransfer struct {
	domain.AbstractAuditableWithUTCDateTimeCustom

	Owner                             *ExternalAssetOwner
	ExternalAssetOwnerTransferDetails *ExternalAssetOwnerTransferDetails
	ExternalID                        *domain.ExternalID
	Status                            investordata.ExternalTransferStatus
	SubStatus                         *investordata.ExternalTransferSubStatus
	PurchasePriceRatio                string
	SettlementDate                    time.Time
	EffectiveDateFrom                 time.Time
	EffectiveDateTo                   time.Time
	LoanID                            int64
	ExternalLoanID                    *domain.ExternalID
	ExternalGroupID                   *domain.ExternalID
	PreviousOwner                     *ExternalAssetOwner
}

func NewExternalAssetOwnerTransfer() *ExternalAssetOwnerTransfer {
	return &ExternalAssetOwnerTransfer{}
}
