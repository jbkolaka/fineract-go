package domain

import "context"

type AccountAssociationsRepository interface {
	Save(ctx context.Context, assoc *AccountAssociations) error
	FindByID(ctx context.Context, id int64) (*AccountAssociations, error)
	FindAll(ctx context.Context) ([]*AccountAssociations, error)
	DeleteByID(ctx context.Context, id int64) error
}
