package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	configurationdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/domain"
	configurationserialization "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/serialization"
	securityservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/security/service"
)

// ExternalServiceWritePlatformServiceJpaRepositoryImpl implements
// ExternalServiceWritePlatformService.
type ExternalServiceWritePlatformServiceJpaRepositoryImpl struct {
	context                 securityservice.PlatformSecurityContext
	repositoryWrapper       configurationdomain.ExternalServicesPropertiesRepositoryWrapper
	repository              configurationdomain.ExternalServicesPropertiesRepository
	fromAPIJSONDeserializer *configurationserialization.ExternalServicesPropertiesCommandFromApiJsonDeserializer
	readPlatformService     ExternalServicesReadPlatformService
}

// sent instead of the SMTP password when the password is not changed
const unchangedPasswordPlaceholder = "XXXX"

func NewExternalServiceWritePlatformServiceJpaRepositoryImpl(
	context securityservice.PlatformSecurityContext,
	repositoryWrapper configurationdomain.ExternalServicesPropertiesRepositoryWrapper,
	repository configurationdomain.ExternalServicesPropertiesRepository,
	fromAPIJSONDeserializer *configurationserialization.ExternalServicesPropertiesCommandFromApiJsonDeserializer,
	readPlatformService ExternalServicesReadPlatformService,
) *ExternalServiceWritePlatformServiceJpaRepositoryImpl {
	return &ExternalServiceWritePlatformServiceJpaRepositoryImpl{
		context:                 context,
		repositoryWrapper:       repositoryWrapper,
		repository:              repository,
		fromAPIJSONDeserializer: fromAPIJSONDeserializer,
		readPlatformService:     readPlatformService,
	}
}

var _ ExternalServiceWritePlatformService = (*ExternalServiceWritePlatformServiceJpaRepositoryImpl)(nil)

func (s *ExternalServiceWritePlatformServiceJpaRepositoryImpl) UpdateExternalServicesProperties(externalServiceName string, command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}
	if err := s.fromAPIJSONDeserializer.ValidateForUpdate(command.JSON(), externalServiceName); err != nil {
		return nil, err
	}
	keyName, err := s.fromAPIJSONDeserializer.GetNameKeys(command.JSON())
	if err != nil {
		return nil, err
	}
	external, err := s.readPlatformService.GetExternalServiceDetailsByServiceName(externalServiceName)
	if err != nil {
		return nil, err
	}
	externalServiceID := external.ID
	changesList := make(map[string]interface{})
	for name := range keyName {
		externalServicesProperties, err := s.repositoryWrapper.FindOneByIDAndName(*externalServiceID, name, externalServiceName)
		if err != nil {
			return nil, err
		}
		changes := updateProperty(externalServicesProperties, command, name)
		for k, v := range changes {
			changesList[k] = v
		}
		if len(changes) > 0 {
			if _, err := s.repository.SaveAndFlush(externalServicesProperties); err != nil {
				return nil, err
			}
		}
	}
	return data.NewCommandProcessingResultBuilder().
		WithCommandID(command.CommandID()).
		WithEntityID(*externalServiceID).
		With(changesList).
		Build(), nil
}

func updateProperty(property *configurationdomain.ExternalServicesProperties, command *api.JsonCommand, paramName string) map[string]interface{} {
	actualChanges := make(map[string]interface{}, 2)

	if command.IsChangeInStringParameterNamed(paramName, property.Value) {
		newValue := command.StringValueOfParameterNamed(paramName)
		if newValue != nil {
			if isUnchangedPasswordPlaceholder(paramName, *newValue) || isMaskedSecretValue(paramName, property.Value, *newValue) {
				// The placeholder or the masked form of the stored secret was sent back, so the stored value is kept.
				return actualChanges
			}
			actualChanges[paramName] = *newValue
			property.UpdateValue(newValue)
		}
	}

	return actualChanges
}

func isUnchangedPasswordPlaceholder(paramName, newValue string) bool {
	return SMTPJSONinputParamsPassword.GetValue() == paramName && unchangedPasswordPlaceholder == newValue
}

func isMaskedSecretValue(paramName, storedValue, newValue string) bool {
	return storedValue != "" && newValue != "" && isSecretProperty(paramName) && newValue == coreservice.MaskValue(storedValue)
}
