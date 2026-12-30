package service

import (
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
	"github.com/shopspring/decimal"
)

// LoanTransferabilityServiceImpl implements LoanTransferabilityService.
type LoanTransferabilityServiceImpl struct {
	delayedSettlementAttributeService DelayedSettlementAttributeService
}

func NewLoanTransferabilityServiceImpl(delayedSettlementAttributeService DelayedSettlementAttributeService) *LoanTransferabilityServiceImpl {
	return &LoanTransferabilityServiceImpl{
		delayedSettlementAttributeService: delayedSettlementAttributeService,
	}
}

var _ LoanTransferabilityService = (*LoanTransferabilityServiceImpl)(nil)

func (s *LoanTransferabilityServiceImpl) IsTransferable(loan *loandomain.Loan, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) (bool, error) {
	shouldValidate, err := s.shouldValidateTransferable(externalAssetOwnerTransfer)
	if err != nil {
		return false, err
	}
	if shouldValidate {
		totalOutstanding := loan.Summary().TotalOutstanding()
		if totalOutstanding == nil {
			return false, nil
		}
		return totalOutstanding.Compare(decimal.Zero) > 0, nil
	}
	return true, nil
}

func (s *LoanTransferabilityServiceImpl) GetDeclinedSubStatus(loan *loandomain.Loan) (investordata.ExternalTransferSubStatus, error) {
	totalOverpaid := loan.TotalOverpaid()
	if totalOverpaid != nil && totalOverpaid.Compare(decimal.Zero) > 0 {
		return investordata.ExternalTransferSubStatusBalanceNegative, nil
	}
	return investordata.ExternalTransferSubStatusBalanceZero, nil
}

func (s *LoanTransferabilityServiceImpl) shouldValidateTransferable(externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) (bool, error) {
	// A sale from the intermediary to the investor is not validated; every other
	// sale is. Decided by the transfers rather than by the SETTLEMENT_MODEL
	// attribute, which may have changed since the sale was initiated.
	if investordata.ExternalTransferStatusPendingIntermediate == externalAssetOwnerTransfer.Status() {
		return true, nil
	}
	underDelayedSettlement, err := s.delayedSettlementAttributeService.IsSaleUnderDelayedSettlement(externalAssetOwnerTransfer)
	if err != nil {
		return false, err
	}
	return !underDelayedSettlement, nil
}
