package domain

import "context"

type FineractEntityToEntityMappingRepositoryWrapper struct {
	fineractEntityToEntityMappingRepository FineractEntityToEntityMappingRepository
}

func NewFineractEntityToEntityMappingRepositoryWrapper(
	fineractEntityToEntityMappingRepository FineractEntityToEntityMappingRepository,
) *FineractEntityToEntityMappingRepositoryWrapper {
	return &FineractEntityToEntityMappingRepositoryWrapper{
		fineractEntityToEntityMappingRepository: fineractEntityToEntityMappingRepository,
	}
}

func (w *FineractEntityToEntityMappingRepositoryWrapper) FindOneWithNotFoundDetection(
	ctx context.Context,
	id int64,
) (*FineractEntityToEntityMapping, error) {
	mapping, err := w.fineractEntityToEntityMappingRepository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if mapping == nil {
		return nil, &FineractEntityAccessNotFoundError{Identifier: id}
	}
	return mapping, nil
}

func (w *FineractEntityToEntityMappingRepositoryWrapper) Delete(
	ctx context.Context,
	mapping *FineractEntityToEntityMapping,
) error {
	return w.fineractEntityToEntityMappingRepository.Delete(ctx, mapping)
}
