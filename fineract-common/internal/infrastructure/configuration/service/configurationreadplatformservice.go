package service

import (
	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
)

// ConfigurationReadPlatformService reads global configuration.
type ConfigurationReadPlatformService interface {
	RetrieveGlobalConfigurationByID(configID int64) (*configurationdata.GlobalConfigurationPropertyData, error)
	RetrieveGlobalConfigurationByName(name string) (*configurationdata.GlobalConfigurationPropertyData, error)
	RetrieveGlobalConfiguration(survey bool) (*configurationdata.GlobalConfigurationData, error)
}
