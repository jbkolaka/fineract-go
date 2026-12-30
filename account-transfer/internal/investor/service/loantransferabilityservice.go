package service

import (
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// LoanTransferabilityService determines whether a loan can be transferred to an
// external asset owner and what sub-status applies when a transfer is declined.
type LoanTransferabilityService interface {
	IsTransferable(loan *loandomain.Loan, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) (bool, error)
	GetDeclinedSubStatus(loan *loandomain.Loan) (investordata.ExternalTransferSubStatus, error)
}
