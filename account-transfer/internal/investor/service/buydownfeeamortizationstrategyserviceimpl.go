package service

import (
	"strings"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data/attribute"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// BuyDownFeeAmortizationStrategyServiceImpl implements the buy-down fee
// amortization strategy for external asset owners.
type BuyDownFeeAmortizationStrategyServiceImpl struct {
	externalAssetOwnerLoanAttributesReadService ExternalAssetOwnerLoanAttributesReadService
	externalAssetOwnerTransferRepository        investordomain.ExternalAssetOwnerTransferRepository
}

func NewBuyDownFeeAmortizationStrategyServiceImpl(
	externalAssetOwnerLoanAttributesReadService ExternalAssetOwnerLoanAttributesReadService,
	externalAssetOwnerTransferRepository investordomain.ExternalAssetOwnerTransferRepository,
) *BuyDownFeeAmortizationStrategyServiceImpl {
	return &BuyDownFeeAmortizationStrategyServiceImpl{
		externalAssetOwnerLoanAttributesReadService: externalAssetOwnerLoanAttributesReadService,
		externalAssetOwnerTransferRepository:        externalAssetOwnerTransferRepository,
	}
}

func (s *BuyDownFeeAmortizationStrategyServiceImpl) ShouldRecognizeImmediately(loan *loandomain.Loan) (bool, error) {
	transfer, err := s.externalAssetOwnerTransferRepository.FindActiveByLoanID(loan.ID())
	if err != nil {
		return false, err
	}
	if transfer == nil {
		return false, nil
	}
	value, err := s.externalAssetOwnerLoanAttributesReadService.ResolveAttributeValue(loan.ID(), loan.ProductID(), attribute.BuyDownFeeAmortizationStrategyImmediate.AttributeKey())
	if err != nil {
		return false, err
	}
	if value == nil {
		return false, nil
	}
	return strings.EqualFold(attribute.BuyDownFeeAmortizationStrategyImmediate.AttributeValue(), *value), nil
}
