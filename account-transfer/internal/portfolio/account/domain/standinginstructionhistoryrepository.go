package domain

import (
	"context"
)

// StandingInstructionHistorySpecification defines a dynamic query predicate (mirroring JpaSpecificationExecutor).
type StandingInstructionHistorySpecification func(query any) any

type StandingInstructionHistoryRepository interface {
	Save(ctx context.Context, history *StandingInstructionHistory) error
	FindByID(ctx context.Context, id int64) (*StandingInstructionHistory, error)
	FindAll(ctx context.Context, specs ...StandingInstructionHistorySpecification) ([]*StandingInstructionHistory, error)
	DeleteByID(ctx context.Context, id int64) error
	ExistsByID(ctx context.Context, id int64) (bool, error)
}
