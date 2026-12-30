package service

import configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"

// ExternalServicesPropertiesReadPlatformService reads external service
// configuration properties.
type ExternalServicesPropertiesReadPlatformService interface {
	RetrieveOne(serviceName string) ([]*configurationdata.ExternalServicesPropertiesData, error)
}
