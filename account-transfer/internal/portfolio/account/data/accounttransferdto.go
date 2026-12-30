package data

import "time"

// AccountTransferDTO mirrors org.apache.fineract.portfolio.account.data.AccountTransferDTO.
type AccountTransferDTO struct {
	TransactionDate            *time.Time
	TransactionAmount          *float64
	FromAccountType            *int
	ToAccountType              *int
	FromAccountID              *int64
	ToAccountID                *int64
	Description                string
	FromTransferType           *int
	ToTransferType             *int
	ChargeID                   *int64
	LoanInstallmentNumber      *int
	TransferType               *int
	NoteText                   *string
	IsRegularTransaction       *bool
	IsExceptionForBalanceCheck *bool
}
