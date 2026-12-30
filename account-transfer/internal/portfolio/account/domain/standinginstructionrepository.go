package domain

import (
	"context"
)

// StandingInstructionSpecification defines a dynamic query predicate (mirroring JpaSpecificationExecutor).
type StandingInstructionSpecification func(query any) any

type StandingInstructionRepository interface {
	// Standard CRUD & Specification methods
	Save(ctx context.Context, instruction *AccountTransferStandingInstruction) error
	FindByID(ctx context.Context, id int64) (*AccountTransferStandingInstruction, error)
	FindAll(ctx context.Context, specs ...StandingInstructionSpecification) ([]*AccountTransferStandingInstruction, error)
	DeleteByID(ctx context.Context, id int64) error

	// Custom Fineract Queries
	ExistsByName(ctx context.Context, name string) (bool, error)
	FindByLoanAccountAndStatus(ctx context.Context, loanID int64, status int) ([]*AccountTransferStandingInstruction, error)
	ExistsByLoanAccountAndStatuses(ctx context.Context, loanID int64, statuses []int) (bool, error)
	FindBySavingsAccountAndStatus(ctx context.Context, savingsAccountID int64, status int) ([]*AccountTransferStandingInstruction, error)
}
