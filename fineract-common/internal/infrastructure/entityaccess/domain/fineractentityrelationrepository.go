package domain

import "context"

type FineractEntityRelationRepository interface {
	FindByID(ctx context.Context, id int64) (*FineractEntityRelation, error)
	FindOneByCodeName(ctx context.Context, codeName string) (*FineractEntityRelation, error)
	Save(ctx context.Context, relation *FineractEntityRelation) error
	Delete(ctx context.Context, relation *FineractEntityRelation) error
}
