package service

import (
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
)

// DelayedSettlementAttributeService determines whether delayed settlement is in
// effect for a loan and whether a sale was initiated under delayed settlement.
type DelayedSettlementAttributeService interface {
	// IsEnabled returns whether the SETTLEMENT_MODEL in force for the loan is
	// DELAYED_SETTLEMENT: the loan-level copy if the loan has one, otherwise
	// the loan product.
	IsEnabled(loanID, loanProductID int64) (bool, error)

	// IsSaleUnderDelayedSettlement returns whether a pending sale was initiated
	// under delayed settlement. This is decided by the transfers of the loan,
	// not by the SETTLEMENT_MODEL attribute, which may have changed between
	// the initiation and the execution of the sale: an intermediary sale, and
	// the investor sale that follows an active intermediary sale, can only be
	// initiated under delayed settlement.
	IsSaleUnderDelayedSettlement(saleTransfer *investordomain.ExternalAssetOwnerTransfer) (bool, error)
}
