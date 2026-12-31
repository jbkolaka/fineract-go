package service

import (
	"context"
)

type FineractEntityAccessReadService interface {
	RetrieveAllSupportedMappingTypes(ctx context.Context) ([]FineractEntityRelationData, error)
	RetrieveOneMapping(ctx context.Context, mapID int64) ([]FineractEntityToEntityMappingData, error)
	RetrieveEntityToEntityMappings(ctx context.Context, mapID, fromID, toID int64) ([]FineractEntityToEntityMappingData, error)
	RetrieveOfficeEntityAccess(ctx context.Context, accessType *FineractEntityAccessType, officeID int64, includeSubOffices bool) (FineractOfficeEntityAccessData, error)
}
