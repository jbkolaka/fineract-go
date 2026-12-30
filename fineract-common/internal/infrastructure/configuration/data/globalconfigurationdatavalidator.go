package data

import (
	"strings"

	configurationallowedvalues "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/allowedvalues"
	configurationconstants "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/constants"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	coreserialization "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
)

// GlobalConfigurationDataValidator validates global configuration requests.
type GlobalConfigurationDataValidator struct {
	fromAPIJSONHelper *coreserialization.FromJSONHelper
}

var updateConfigurationDataParameters = map[string]struct{}{
	configurationconstants.LocaleParamName:     {},
	configurationconstants.DateFormatParamName: {},
	configurationconstants.Enabled:             {},
	configurationconstants.Value:               {},
	configurationconstants.DateValue:           {},
	configurationconstants.StringValue:         {},
}

func NewGlobalConfigurationDataValidator(fromAPIJSONHelper *coreserialization.FromJSONHelper) *GlobalConfigurationDataValidator {
	return &GlobalConfigurationDataValidator{fromAPIJSONHelper: fromAPIJSONHelper}
}

func (v *GlobalConfigurationDataValidator) ValidateForUpdate(command *api.JsonCommand) error {
	json := command.JSON()
	if strings.TrimSpace(json) == "" {
		return coreexception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	if err := v.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, updateConfigurationDataParameters); err != nil {
		return err
	}

	var dataValidationErrors []*coredata.APIParameterError
	baseDataValidator := coredata.NewDataValidatorBuilder(&dataValidationErrors).
		Resource(configurationconstants.ConfigurationResourceName)
	element, err := v.fromAPIJSONHelper.Parse(json)
	if err != nil {
		return err
	}

	if v.fromAPIJSONHelper.ParameterExists(configurationconstants.Enabled, element) {
		// checked as sent: extracting it first turns any text but "true" (e.g. "yes please") into false
		var enabled *coreserialization.JsonElement
		if jsonElement, ok := element.(*coreserialization.JsonElement); ok {
			enabled = jsonElement.GetAsJSONObject().Get(configurationconstants.Enabled)
		}
		if !isTrueOrFalse(enabled) {
			var value interface{}
			if enabled != nil && !enabled.IsJSONNull() {
				value = enabled.String()
			}
			baseDataValidator.Reset().Parameter(configurationconstants.Enabled).Value(value).
				FailWithCodeAndMessage("must.be.true.or.false", "The parameter `enabled` must be true or false.")
		}
	}

	if v.fromAPIJSONHelper.ParameterExists(configurationconstants.Value, element) {
		valueStr := v.fromAPIJSONHelper.ExtractLongNamed(configurationconstants.Value, element)
		baseDataValidator.Reset().Parameter(configurationconstants.Value).Value(valueStr).ZeroOrPositiveAmount()
	}

	if v.fromAPIJSONHelper.ParameterExists(configurationconstants.DateValue, element) {
		dateValue := v.fromAPIJSONHelper.ExtractLocalDateNamed(configurationconstants.DateValue, element)
		baseDataValidator.Reset().Parameter(configurationconstants.DateValue).Value(dateValue).NotNull()
	}

	if v.fromAPIJSONHelper.ParameterExists(configurationconstants.StringValue, element) {
		stringValue := v.fromAPIJSONHelper.ExtractStringNamed(configurationconstants.StringValue, element)
		baseDataValidator.Reset().Parameter(configurationconstants.StringValue).Value(stringValue).NotNull()
	}

	if len(dataValidationErrors) > 0 {
		return coreexception.NewPlatformAPIDataValidationException(dataValidationErrors)
	}
	return nil
}

// isTrueOrFalse reports whether the value is a JSON boolean, or the text
// "true" / "false" in any case and without padding — exactly what the boolean
// extraction reads as true or false (Boolean.parseBoolean does not trim).
func isTrueOrFalse(value *coreserialization.JsonElement) bool {
	if value == nil || !value.IsJSONPrimitive() {
		return false
	}
	if value.IsBoolean() {
		return true
	}
	if !value.IsString() {
		return false
	}
	text := value.AsString()
	return strings.EqualFold(text, "true") || strings.EqualFold(text, "false")
}

// ValidateAllowedValues checks a stringValue against the allowed values of the
// configuration it is sent to. Runs after ValidateForUpdate, once the
// configuration is loaded, so a malformed request still fails before the
// configuration is looked up, and after the trap door check, so a locked
// configuration is reported as such.
func (v *GlobalConfigurationDataValidator) ValidateAllowedValues(command *api.JsonCommand, configName string) error {
	allowedValues, err := configurationallowedvalues.FindGlobalConfigurationAllowedValues(configName)
	if err != nil {
		return err
	}
	// a blank stringValue is extracted as null, which ValidateForUpdate already reports
	stringValue := command.StringValueOfParameterNamedAllowingNull(configurationconstants.StringValue)
	if allowedValues == nil || stringValue == nil {
		return nil
	}

	var dataValidationErrors []*coredata.APIParameterError
	baseDataValidator := coredata.NewDataValidatorBuilder(&dataValidationErrors).
		Resource(configurationconstants.ConfigurationResourceName)
	for _, element := range allowedValues.Elements(stringValue) {
		baseDataValidator.Reset().Parameter(configurationconstants.StringValue).Value(element).
			IsOneOfTheseStringValues(allowedValues.Values())
	}
	if len(dataValidationErrors) > 0 {
		return coreexception.NewPlatformAPIDataValidationException(dataValidationErrors)
	}
	return nil
}
