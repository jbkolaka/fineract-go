package serialization

import (
	"strings"

	configurationexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/exception"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	coreserialization "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
)

// ExternalServicesPropertiesCommandFromApiJsonDeserializer is the deserializer
// for external services properties JSON.
type ExternalServicesPropertiesCommandFromApiJsonDeserializer struct {
	fromAPIJSONHelper *coreserialization.FromJSONHelper
}

var (
	s3SupportedParameters           = map[string]struct{}{"s3_access_key": {}, "s3_bucket_name": {}, "s3_secret_key": {}}
	smtpSupportedParameters         = map[string]struct{}{"username": {}, "password": {}, "host": {}, "port": {}, "useTLS": {}, "fromEmail": {}, "fromName": {}}
	smsSupportedParameters          = map[string]struct{}{"host_name": {}, "port_number": {}, "end_point": {}, "tenant_app_key": {}}
	notificationSupportedParameters = map[string]struct{}{"server_key": {}, "gcm_end_point": {}, "fcm_end_point": {}}
)

func NewExternalServicesPropertiesCommandFromApiJsonDeserializer(
	fromAPIJSONHelper *coreserialization.FromJSONHelper,
) *ExternalServicesPropertiesCommandFromApiJsonDeserializer {
	return &ExternalServicesPropertiesCommandFromApiJsonDeserializer{fromAPIJSONHelper: fromAPIJSONHelper}
}

func (d *ExternalServicesPropertiesCommandFromApiJsonDeserializer) ValidateForUpdate(json, externalServiceName string) error {
	if strings.TrimSpace(json) == "" {
		return coreexception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	switch externalServiceName {
	case "S3":
		if err := d.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, s3SupportedParameters); err != nil {
			return err
		}
	case "SMTP":
		if err := d.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, smtpSupportedParameters); err != nil {
			return err
		}
	case "SMS":
		if err := d.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, smsSupportedParameters); err != nil {
			return err
		}
	case "NOTIFICATION":
		if err := d.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, notificationSupportedParameters); err != nil {
			return err
		}
	default:
		return configurationexception.NewExternalServiceConfigurationNotFoundExceptionByServiceName(externalServiceName)
	}

	return nil
}

func (d *ExternalServicesPropertiesCommandFromApiJsonDeserializer) GetNameKeys(json string) (map[string]struct{}, error) {
	jsonMap, err := d.fromAPIJSONHelper.ExtractDataMap(nil, json)
	if err != nil {
		return nil, err
	}
	result := make(map[string]struct{}, len(jsonMap))
	for k := range jsonMap {
		result[k] = struct{}{}
	}
	return result, nil
}
