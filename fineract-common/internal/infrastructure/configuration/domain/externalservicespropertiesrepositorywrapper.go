package domain

import configurationexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/exception"

// ExternalServicesPropertiesRepositoryWrapper wraps
// ExternalServicesPropertiesRepository.
type ExternalServicesPropertiesRepositoryWrapper struct {
	repository ExternalServicesPropertiesRepository
}

func NewExternalServicesPropertiesRepositoryWrapper(repository ExternalServicesPropertiesRepository) *ExternalServicesPropertiesRepositoryWrapper {
	return &ExternalServicesPropertiesRepositoryWrapper{repository: repository}
}

func (w *ExternalServicesPropertiesRepositoryWrapper) FindOneByIDAndName(id int64, name, externalServiceName string) (*ExternalServicesProperties, error) {
	externalServicesProperties, err := w.repository.FindOneByExternalServicePropertiesPK(name, id)
	if err != nil {
		return nil, err
	}
	if externalServicesProperties == nil {
		return nil, configurationexception.NewExternalServiceConfigurationNotFoundException(externalServiceName, name)
	}
	return externalServicesProperties, nil
}
