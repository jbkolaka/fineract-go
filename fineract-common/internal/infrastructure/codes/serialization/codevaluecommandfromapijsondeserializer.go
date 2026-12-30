package serialization

import (
	"strings"

	codeconstants "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	coreserialization "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
)

// CodeValueCommandFromApiJsonDeserializer is the deserializer for code value
// JSON to validate API requests.
type CodeValueCommandFromApiJsonDeserializer struct {
	fromAPIJSONHelper *coreserialization.FromJSONHelper
}

// The parameters supported for this command.
var codeValueSupportedParameters = codeconstants.CodevalueJSONinputParamsGetAllValues()

func NewCodeValueCommandFromApiJsonDeserializer(fromAPIJSONHelper *coreserialization.FromJSONHelper) *CodeValueCommandFromApiJsonDeserializer {
	return &CodeValueCommandFromApiJsonDeserializer{fromAPIJSONHelper: fromAPIJSONHelper}
}

func (d *CodeValueCommandFromApiJsonDeserializer) ValidateForCreate(json string) error {
	if strings.TrimSpace(json) == "" {
		return coreexception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	if err := d.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, codeValueSupportedParameters); err != nil {
		return err
	}

	var dataValidationErrors []*coredata.APIParameterError
	baseDataValidator := coredata.NewDataValidatorBuilder(&dataValidationErrors).Resource("code.value")

	element, err := d.fromAPIJSONHelper.Parse(json)
	if err != nil {
		return err
	}

	name := d.fromAPIJSONHelper.ExtractStringNamed(codeconstants.CodevalueJSONinputParamsName.GetValue(), element)
	baseDataValidator.Reset().Parameter(codeconstants.CodevalueJSONinputParamsName.GetValue()).Value(name).NotBlank().NotExceedingLengthOf(100)

	if d.fromAPIJSONHelper.ParameterExists(codeconstants.CodevalueJSONinputParamsDescription.GetValue(), element) {
		description := d.fromAPIJSONHelper.ExtractStringNamed(codeconstants.CodevalueJSONinputParamsDescription.GetValue(), element)
		baseDataValidator.Reset().Parameter(codeconstants.CodevalueJSONinputParamsDescription.GetValue()).Value(description).
			NotExceedingLengthOf(500)
	}

	if d.fromAPIJSONHelper.ParameterExists(codeconstants.CodevalueJSONinputParamsPosition.GetValue(), element) {
		// Validate input value is a valid Integer
		d.fromAPIJSONHelper.ExtractIntegerSansLocaleNamed(codeconstants.CodevalueJSONinputParamsPosition.GetValue(), element)
	}

	if d.fromAPIJSONHelper.ParameterExists(codeconstants.CodevalueJSONinputParamsIsActive.GetValue(), element) {
		isActive := d.fromAPIJSONHelper.ExtractBooleanNamed(codeconstants.CodevalueJSONinputParamsIsActive.GetValue(), element)
		baseDataValidator.Reset().Parameter(codeconstants.CodevalueJSONinputParamsIsActive.GetValue()).Value(isActive).ValidateForBooleanValue()
	}

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func (d *CodeValueCommandFromApiJsonDeserializer) ValidateForUpdate(json string) error {
	if strings.TrimSpace(json) == "" {
		return coreexception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	if err := d.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, codeValueSupportedParameters); err != nil {
		return err
	}

	var dataValidationErrors []*coredata.APIParameterError
	baseDataValidator := coredata.NewDataValidatorBuilder(&dataValidationErrors).Resource("code.value")

	element, err := d.fromAPIJSONHelper.Parse(json)
	if err != nil {
		return err
	}

	if d.fromAPIJSONHelper.ParameterExists(codeconstants.CodevalueJSONinputParamsName.GetValue(), element) {
		name := d.fromAPIJSONHelper.ExtractStringNamed(codeconstants.CodevalueJSONinputParamsName.GetValue(), element)
		baseDataValidator.Reset().Parameter(codeconstants.CodevalueJSONinputParamsName.GetValue()).Value(name).NotBlank().NotExceedingLengthOf(100)
	}
	if d.fromAPIJSONHelper.ParameterExists(codeconstants.CodevalueJSONinputParamsDescription.GetValue(), element) {
		description := d.fromAPIJSONHelper.ExtractStringNamed(codeconstants.CodevalueJSONinputParamsDescription.GetValue(), element)
		baseDataValidator.Reset().Parameter(codeconstants.CodevalueJSONinputParamsDescription.GetValue()).Value(description).
			NotExceedingLengthOf(500)
	}

	if d.fromAPIJSONHelper.ParameterExists(codeconstants.CodevalueJSONinputParamsPosition.GetValue(), element) {
		// Validate input value is a valid Integer
		d.fromAPIJSONHelper.ExtractIntegerSansLocaleNamed(codeconstants.CodevalueJSONinputParamsPosition.GetValue(), element)
	}

	if d.fromAPIJSONHelper.ParameterExists(codeconstants.CodevalueJSONinputParamsIsActive.GetValue(), element) {
		isActive := d.fromAPIJSONHelper.ExtractBooleanNamed(codeconstants.CodevalueJSONinputParamsIsActive.GetValue(), element)
		baseDataValidator.Reset().Parameter(codeconstants.CodevalueJSONinputParamsIsActive.GetValue()).Value(isActive).ValidateForBooleanValue()
	}

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

// CodeValueCommandFromAPIJSONDeserializer is kept as an alias for the original JSON casing.
type CodeValueCommandFromAPIJSONDeserializer = CodeValueCommandFromApiJsonDeserializer

func NewCodeValueCommandFromAPIJSONDeserializer(fromAPIJSONHelper *coreserialization.FromJSONHelper) *CodeValueCommandFromAPIJSONDeserializer {
	return &CodeValueCommandFromAPIJSONDeserializer{fromAPIJSONHelper: fromAPIJSONHelper}
}
