package serialization

import (
	"strings"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	coreserialization "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
)

// CodeCommandFromApiJsonDeserializer is the deserializer for code JSON to
// validate API requests.
type CodeCommandFromApiJsonDeserializer struct {
	fromAPIJSONHelper *coreserialization.FromJSONHelper
}

// The parameters supported for this command.
var codeSupportedParameters = map[string]struct{}{
	"name": {},
}

func NewCodeCommandFromApiJsonDeserializer(fromAPIJSONHelper *coreserialization.FromJSONHelper) *CodeCommandFromApiJsonDeserializer {
	return &CodeCommandFromApiJsonDeserializer{fromAPIJSONHelper: fromAPIJSONHelper}
}

func (d *CodeCommandFromApiJsonDeserializer) ValidateForCreate(json string) error {
	if strings.TrimSpace(json) == "" {
		return coreexception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	if err := d.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, codeSupportedParameters); err != nil {
		return err
	}

	var dataValidationErrors []*coredata.APIParameterError
	baseDataValidator := coredata.NewDataValidatorBuilder(&dataValidationErrors).Resource("code")

	element, err := d.fromAPIJSONHelper.Parse(json)
	if err != nil {
		return err
	}

	name := d.fromAPIJSONHelper.ExtractStringNamed("name", element)
	baseDataValidator.Reset().Parameter("name").Value(name).NotBlank().NotExceedingLengthOf(100)

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func (d *CodeCommandFromApiJsonDeserializer) ValidateForUpdate(json string) error {
	if strings.TrimSpace(json) == "" {
		return coreexception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	if err := d.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, codeSupportedParameters); err != nil {
		return err
	}

	var dataValidationErrors []*coredata.APIParameterError
	baseDataValidator := coredata.NewDataValidatorBuilder(&dataValidationErrors).Resource("code")

	element, err := d.fromAPIJSONHelper.Parse(json)
	if err != nil {
		return err
	}
	if d.fromAPIJSONHelper.ParameterExists("name", element) {
		name := d.fromAPIJSONHelper.ExtractStringNamed("name", element)
		baseDataValidator.Reset().Parameter("name").Value(name).NotBlank().NotExceedingLengthOf(100)
	}

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func throwExceptionIfValidationWarningsExist(dataValidationErrors []*coredata.APIParameterError) error {
	if len(dataValidationErrors) > 0 {
		return coreexception.NewPlatformAPIDataValidationException(
			"validation.msg.validation.errors.exist", "Validation errors exist.", dataValidationErrors)
	}
	return nil
}

// CodeCommandFromAPIJSONDeserializer is kept as an alias for the original JSON casing.
type CodeCommandFromAPIJSONDeserializer = CodeCommandFromApiJsonDeserializer

func NewCodeCommandFromAPIJSONDeserializer(fromAPIJSONHelper *coreserialization.FromJSONHelper) *CodeCommandFromAPIJSONDeserializer {
	return &CodeCommandFromAPIJSONDeserializer{fromAPIJSONHelper: fromAPIJSONHelper}
}
