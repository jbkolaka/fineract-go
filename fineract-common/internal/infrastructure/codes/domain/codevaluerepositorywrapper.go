package domain

import (
	codeexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/exception"
)

// CodeValueRepositoryWrapper is a wrapper for CodeValueRepository that checks
// if a CodeValue is returned when using findOne and findByCodeNameAndId
// repository methods and throws an appropriate not found exception.
//
// This is to avoid need for checking and throwing in multiple areas of code
// base where CodeValueRepository is required.
type CodeValueRepositoryWrapper struct {
	repository CodeValueRepository
}

func NewCodeValueRepositoryWrapper(repository CodeValueRepository) *CodeValueRepositoryWrapper {
	return &CodeValueRepositoryWrapper{repository: repository}
}

func (w *CodeValueRepositoryWrapper) FindOneWithNotFoundDetection(id int64) (*CodeValue, error) {
	codeValue, err := w.repository.FindByID(id)
	if err != nil {
		return nil, err
	}
	if codeValue == nil {
		return nil, codeexception.NewCodeValueNotFoundExceptionByID(id)
	}
	return codeValue, nil
}

func (w *CodeValueRepositoryWrapper) FindOneByCodeNameAndIDWithNotFoundDetection(codeName string, id int64) (*CodeValue, error) {
	codeValue, err := w.repository.FindByCodeNameAndID(codeName, id)
	if err != nil {
		return nil, err
	}
	if codeValue == nil {
		return nil, codeexception.NewCodeValueNotFoundExceptionByCodeNameAndID(codeName, id)
	}
	return codeValue, nil
}

func (w *CodeValueRepositoryWrapper) FindOneByCodeNameAndLabelWithNotFoundDetection(codeName, label string) (*CodeValue, error) {
	codeValue, err := w.repository.FindByCodeNameAndLabel(codeName, label)
	if err != nil {
		return nil, err
	}
	if codeValue == nil {
		return nil, codeexception.NewCodeValueNotFoundExceptionByCodeNameAndLabel(codeName, label)
	}
	return codeValue, nil
}
