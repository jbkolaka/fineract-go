package service

import configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"

// ConfigurationReadPlatformService reads global configuration properties.
type ConfigurationReadPlatformService interface {
	RetrieveGlobalConfiguration(survey bool) (*configurationdata.GlobalConfigurationData, error)
	RetrieveGlobalConfigurationByID(configID int64) (*configurationdata.GlobalConfigurationPropertyData, error)
	RetrieveGlobalConfigurationByName(name string) (*configurationdata.GlobalConfigurationPropertyData, error)
}
