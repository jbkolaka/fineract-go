package domain

import (
	"context"
)

// AccountTransferSpecification defines a dynamic query predicate (mirroring JpaSpecificationExecutor).
type AccountTransferSpecification func(query any) any

type AccountTransferRepository interface {
	// Standard CRUD & Specification methods
	Save(ctx context.Context, tx *AccountTransferTransaction) error
	FindByID(ctx context.Context, id int64) (*AccountTransferTransaction, error)
	FindAll(ctx context.Context, specs ...AccountTransferSpecification) ([]*AccountTransferTransaction, error)
	DeleteByID(ctx context.Context, id int64) error

	// Custom Fineract Queries
	FindByFromLoanID(ctx context.Context, accountNumber int64) ([]*AccountTransferTransaction, error)
	FindAllByLoanID(ctx context.Context, accountNumber int64) ([]*AccountTransferTransaction, error)
	FindByToLoanTransactionID(ctx context.Context, loanTransactionID int64) (*AccountTransferTransaction, error)
	FindByToLoanTransactions(ctx context.Context, loanTransactionIDs []int64) ([]*AccountTransferTransaction, error)
	FindByFromLoanTransactions(ctx context.Context, loanTransactionIDs []int64) ([]*AccountTransferTransaction, error)
	FindBySavingsTransactionIDs(ctx context.Context, savingsTransactionIDs []int64) ([]*AccountTransferTransaction, error)
}
