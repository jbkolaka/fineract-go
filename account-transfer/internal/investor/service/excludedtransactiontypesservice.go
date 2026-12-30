package service

import (
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// ExcludedTransactionTypesService tells whether a loan transaction type must be
// kept out of external asset owner accounting and reporting for a given loan,
// based on its EXCLUDED_TRANSACTION_TYPES attribute (loan-level copy first,
// loan product otherwise).
type ExcludedTransactionTypesService interface {
	IsExcluded(loanID, loanProductID int64, transactionType *loandomain.LoanTransactionType) (bool, error)
}
