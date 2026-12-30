package service

import (
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// LoanAccountOwnerTransferService handles loan ownership transfer when a loan
// is closed or overpaid.
type LoanAccountOwnerTransferService interface {
	HandleLoanClosedOrOverpaid(loan *loandomain.Loan) error
}
