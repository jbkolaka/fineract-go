package serialization

import (
	"strings"

	configurationcommand "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/command"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	coreserialization "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
)

// GlobalConfigurationCommandFromApiJsonDeserializer is the deserializer for
// UpdateGlobalConfigurationCommand.
type GlobalConfigurationCommandFromApiJsonDeserializer struct {
	*coreserialization.AbstractFromAPIJSONDeserializer[*configurationcommand.UpdateGlobalConfigurationCommand]

	fromAPIJSONHelper *coreserialization.FromJSONHelper
}

// The parameters supported for this command.
var globalConfigurationSupportedParameters = map[string]struct{}{
	"globalConfiguration": {},
}

func NewGlobalConfigurationCommandFromApiJsonDeserializer(
	fromAPIJSONHelper *coreserialization.FromJSONHelper,
) *GlobalConfigurationCommandFromApiJsonDeserializer {
	return &GlobalConfigurationCommandFromApiJsonDeserializer{
		AbstractFromAPIJSONDeserializer: coreserialization.NewAbstractFromAPIJSONDeserializer[*configurationcommand.UpdateGlobalConfigurationCommand](),
		fromAPIJSONHelper:               fromAPIJSONHelper,
	}
}

func (d *GlobalConfigurationCommandFromApiJsonDeserializer) CommandFromAPIJSON(json string) (*configurationcommand.UpdateGlobalConfigurationCommand, error) {
	if strings.TrimSpace(json) == "" {
		return nil, coreexception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	if err := d.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, globalConfigurationSupportedParameters); err != nil {
		return nil, err
	}

	var cmd configurationcommand.UpdateGlobalConfigurationCommand
	if err := d.fromAPIJSONHelper.FromJSON(json, &cmd); err != nil {
		return nil, err
	}
	return &cmd, nil
}
