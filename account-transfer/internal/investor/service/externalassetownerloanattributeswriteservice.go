package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// ExternalAssetOwnerLoanAttributesWriteService writes external asset owner loan
// attributes.
type ExternalAssetOwnerLoanAttributesWriteService interface {
	CopyLoanProductAttributesIfAbsent(loan *loandomain.Loan, saleTransfer *investordomain.ExternalAssetOwnerTransfer) error
	UpdateLoanAttribute(command *api.JsonCommand) (*data.CommandProcessingResult, error)

	// LockLoanLevelCopy serialises a settlement model correction with transfer
	// initiation on the same loan. Call it before any other read of the
	// transaction, so that on REPEATABLE READ databases the later reads see what
	// the lock holder committed.
	LockLoanLevelCopy(loanID int64) error
}
