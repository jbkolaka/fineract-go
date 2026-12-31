package domain

import (
	"context"
	"fmt"
)

type FineractEntityAccessNotFoundError struct {
	Identifier any
}

func (e *FineractEntityAccessNotFoundError) Error() string {
	return fmt.Sprintf("fineract entity access with identifier %v does not exist", e.Identifier)
}

type FineractEntityRelationRepositoryWrapper struct {
	fineractEntityRelationRepository FineractEntityRelationRepository
}

func NewFineractEntityRelationRepositoryWrapper(
	fineractEntityRelationRepository FineractEntityRelationRepository,
) *FineractEntityRelationRepositoryWrapper {
	return &FineractEntityRelationRepositoryWrapper{
		fineractEntityRelationRepository: fineractEntityRelationRepository,
	}
}

func (w *FineractEntityRelationRepositoryWrapper) FindOneWithNotFoundDetection(
	ctx context.Context,
	id int64,
) (*FineractEntityRelation, error) {
	relation, err := w.fineractEntityRelationRepository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if relation == nil {
		return nil, &FineractEntityAccessNotFoundError{Identifier: id}
	}
	return relation, nil
}

func (w *FineractEntityRelationRepositoryWrapper) FindOneByCodeName(
	ctx context.Context,
	codeName string,
) (*FineractEntityRelation, error) {
	fineractEntityRelation, err := w.fineractEntityRelationRepository.FindOneByCodeName(ctx, codeName)
	if err != nil {
		return nil, err
	}
	if fineractEntityRelation == nil {
		return nil, &FineractEntityAccessNotFoundException{Identifier: codeName}
	}
	return fineractEntityRelation, nil
}
