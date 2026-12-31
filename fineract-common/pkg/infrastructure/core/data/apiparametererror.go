package data

import core "github.com/jbkolaka/fineract-go/fineract-common/core"

// APIParameterError is the shared validation error type (see core.ApiParameterError).

// APIParameterErrorGeneralError creates a general API parameter error.
func APIParameterErrorGeneralError(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *APIParameterError {
	v := core.GeneralError(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...)
	return &v
}

// APIParameterErrorResourceIdentifierNotFound creates a resource-not-found error.
func APIParameterErrorResourceIdentifierNotFound(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *APIParameterError {
	v := core.ResourceIdentifierNotFoundError(globalisationMessageCode, defaultUserMessage, defaultUserMessageArgs...)
	return &v
}

// APIParameterErrorParameterError creates a parameter error.
func APIParameterErrorParameterError(globalisationMessageCode, developerMessage, parameterName string, defaultUserMessageArgs ...interface{}) *APIParameterError {
	v := core.ParameterError(globalisationMessageCode, developerMessage, parameterName, defaultUserMessageArgs...)
	if len(defaultUserMessageArgs) > 0 {
		v.Value = defaultUserMessageArgs[0]
	}
	return &v
}

// APIParameterErrorParameterErrorSimple creates a parameter error (single message).
func APIParameterErrorParameterErrorSimple(globalisationMessageCode, defaultUserMessage, parameterName string, defaultUserMessageArgs ...interface{}) *APIParameterError {
	v := core.ParameterError(globalisationMessageCode, defaultUserMessage, parameterName, defaultUserMessageArgs...)
	return &v
}

// APIParameterErrorParameterErrorWithValue creates a parameter error with a value.
func APIParameterErrorParameterErrorWithValue(globalisationMessageCode, defaultUserMessage, parameterName, value string, defaultUserMessageArgs ...interface{}) *APIParameterError {
	v := core.ParameterErrorWithValue(globalisationMessageCode, defaultUserMessage, parameterName, value, defaultUserMessageArgs...)
	return &v
}

// newPlatformAPIDataValidationException builds a validation exception from the
// validation errors collected by the data package validators.
func newPlatformAPIDataValidationException(code, message string, errors []*APIParameterError) error {
	converted := make([]core.ApiParameterError, 0, len(errors))
	for _, err := range errors {
		if err != nil {
			converted = append(converted, *err)
		}
	}
	return &core.PlatformApiDataValidationException{Errors: converted}
}
