package service

import (
	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
	gcmdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/gcm/domain"
	smsdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/sms/data"
)

// ExternalServicesPropertiesReadPlatformService reads external services properties.
type ExternalServicesPropertiesReadPlatformService interface {
	GetS3Credentials() (*configurationdata.S3CredentialsData, error)
	GetSMTPCredentials() (*configurationdata.SMTPCredentialsData, error)
	GetSMSGateway() (*smsdata.MessageGatewayConfigurationData, error)
	RetrieveOne(serviceName string) ([]*configurationdata.ExternalServicesPropertiesData, error)
	GetNotificationConfiguration() (*gcmdomain.NotificationConfigurationData, error)
}
