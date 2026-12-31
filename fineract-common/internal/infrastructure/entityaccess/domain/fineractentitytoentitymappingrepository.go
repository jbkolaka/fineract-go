package domain

import "context"

type FineractEntityToEntityMappingRepository interface {
	FindByID(ctx context.Context, id int64) (*FineractEntityToEntityMapping, error)
	FindListByProductID(ctx context.Context, relID *FineractEntityRelation, toID *int64, fromID *int64) (*FineractEntityToEntityMapping, error)
	FindByRelationID(ctx context.Context, relationID *FineractEntityRelation) ([]FineractEntityToEntityMappingIdsView, error)
	Save(ctx context.Context, mapping *FineractEntityToEntityMapping) error
	Delete(ctx context.Context, mapping *FineractEntityToEntityMapping) error
}
