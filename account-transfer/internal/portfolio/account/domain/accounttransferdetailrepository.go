package domain

import (
	"context"
)

// AccountTransferDetailSpecification defines a dynamic query predicate (mirroring JpaSpecificationExecutor).
type AccountTransferDetailSpecification func(query any) any

type AccountTransferDetailRepository interface {
	Save(ctx context.Context, detail *AccountTransferDetails) error
	FindByID(ctx context.Context, id int64) (*AccountTransferDetails, error)
	FindAll(ctx context.Context, specs ...AccountTransferDetailSpecification) ([]*AccountTransferDetails, error)
	DeleteByID(ctx context.Context, id int64) error
	ExistsByID(ctx context.Context, id int64) (bool, error)
}
