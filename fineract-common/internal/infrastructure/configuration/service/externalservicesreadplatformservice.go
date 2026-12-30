package service

import configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"

// ExternalServicesReadPlatformService reads external service data.
type ExternalServicesReadPlatformService interface {
	GetExternalServiceDetailsByServiceName(serviceName string) (*configurationdata.ExternalServicesData, error)
}
