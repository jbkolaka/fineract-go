package domain

import (
	configexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/exception"
)

// GlobalConfigurationRepositoryWrapper wraps GlobalConfigurationRepository
// with not-found checking and cache management helpers.
type GlobalConfigurationRepositoryWrapper struct {
	repository GlobalConfigurationRepository
}

func NewGlobalConfigurationRepositoryWrapper(repository GlobalConfigurationRepository) GlobalConfigurationRepositoryWrapper {
	return GlobalConfigurationRepositoryWrapper{repository: repository}
}

func (w GlobalConfigurationRepositoryWrapper) FindOneByNameWithNotFoundDetection(name string) (*GlobalConfigurationProperty, error) {
	if w.repository == nil {
		return nil, configexception.NewGlobalConfigurationPropertyNotFoundExceptionByName(name)
	}
	entity, err := w.repository.FindOneByName(name)
	if err != nil {
		return nil, err
	}
	if entity == nil {
		return nil, configexception.NewGlobalConfigurationPropertyNotFoundExceptionByName(name)
	}
	return entity, nil
}

func (w GlobalConfigurationRepositoryWrapper) FindOneByNameForUpdateWithNotFoundDetection(name string) (*GlobalConfigurationProperty, error) {
	if w.repository == nil {
		return nil, configexception.NewGlobalConfigurationPropertyNotFoundExceptionByName(name)
	}
	entity, err := w.repository.FindOneByNameForUpdate(name)
	if err != nil {
		return nil, err
	}
	if entity == nil {
		return nil, configexception.NewGlobalConfigurationPropertyNotFoundExceptionByName(name)
	}
	return entity, nil
}

func (w GlobalConfigurationRepositoryWrapper) FindOneWithNotFoundDetection(id int64) (*GlobalConfigurationProperty, error) {
	if w.repository == nil {
		return nil, configexception.NewGlobalConfigurationPropertyNotFoundException(id)
	}
	entity, err := w.repository.FindByID(id)
	if err != nil {
		return nil, err
	}
	if entity == nil {
		return nil, configexception.NewGlobalConfigurationPropertyNotFoundException(id)
	}
	return entity, nil
}

func (w GlobalConfigurationRepositoryWrapper) Save(entity *GlobalConfigurationProperty) error {
	if w.repository == nil {
		return nil
	}
	_, err := w.repository.Save(entity)
	return err
}

func (w GlobalConfigurationRepositoryWrapper) RemoveFromCache() error {
	return nil
}
