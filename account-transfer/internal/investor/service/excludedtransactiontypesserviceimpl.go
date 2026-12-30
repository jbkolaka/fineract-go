package service

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data/attribute"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// ExcludedTransactionTypesServiceImpl implements ExcludedTransactionTypesService.
type ExcludedTransactionTypesServiceImpl struct {
	externalAssetOwnerLoanAttributesReadService ExternalAssetOwnerLoanAttributesReadService
}

func NewExcludedTransactionTypesServiceImpl(
	externalAssetOwnerLoanAttributesReadService ExternalAssetOwnerLoanAttributesReadService,
) *ExcludedTransactionTypesServiceImpl {
	return &ExcludedTransactionTypesServiceImpl{
		externalAssetOwnerLoanAttributesReadService: externalAssetOwnerLoanAttributesReadService,
	}
}

var _ ExcludedTransactionTypesService = (*ExcludedTransactionTypesServiceImpl)(nil)

func (s *ExcludedTransactionTypesServiceImpl) IsExcluded(loanID, loanProductID int64, transactionType *loandomain.LoanTransactionType) (bool, error) {
	// an unresolvable transaction type can never be configured as excluded
	if transactionType == nil || loandomain.LoanTransactionTypeInvalid == *transactionType {
		return false, nil
	}
	attributeValue, err := s.externalAssetOwnerLoanAttributesReadService.ResolveAttributeValue(loanID, loanProductID, attribute.ExcludedTransactionTypesAttributeKey)
	if err != nil {
		return false, err
	}
	return attribute.ContainsExcludedTransactionType(*attributeValue, transactionType), nil
}
