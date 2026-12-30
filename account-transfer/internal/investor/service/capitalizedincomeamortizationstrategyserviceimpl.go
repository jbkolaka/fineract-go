package service

import (
	"strings"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data/attribute"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// CapitalizedIncomeAmortizationStrategyServiceImpl implements the capitalized
// income amortization strategy for external asset owners.
type CapitalizedIncomeAmortizationStrategyServiceImpl struct {
	externalAssetOwnerLoanAttributesReadService ExternalAssetOwnerLoanAttributesReadService
	externalAssetOwnerTransferRepository        investordomain.ExternalAssetOwnerTransferRepository
}

func NewCapitalizedIncomeAmortizationStrategyServiceImpl(
	externalAssetOwnerLoanAttributesReadService ExternalAssetOwnerLoanAttributesReadService,
	externalAssetOwnerTransferRepository investordomain.ExternalAssetOwnerTransferRepository,
) *CapitalizedIncomeAmortizationStrategyServiceImpl {
	return &CapitalizedIncomeAmortizationStrategyServiceImpl{
		externalAssetOwnerLoanAttributesReadService: externalAssetOwnerLoanAttributesReadService,
		externalAssetOwnerTransferRepository:        externalAssetOwnerTransferRepository,
	}
}

func (s *CapitalizedIncomeAmortizationStrategyServiceImpl) ShouldRecognizeImmediately(loan *loandomain.Loan) (bool, error) {
	transfer, err := s.externalAssetOwnerTransferRepository.FindActiveByLoanID(loan.ID())
	if err != nil {
		return false, err
	}
	if transfer == nil {
		return false, nil
	}
	value, err := s.externalAssetOwnerLoanAttributesReadService.ResolveAttributeValue(loan.ID(), loan.ProductID(), attribute.CapitalizedIncomeAmortizationStrategyImmediate.AttributeKey())
	if err != nil {
		return false, err
	}
	if value == nil {
		return false, nil
	}
	return strings.EqualFold(attribute.CapitalizedIncomeAmortizationStrategyImmediate.AttributeValue(), *value), nil
}
