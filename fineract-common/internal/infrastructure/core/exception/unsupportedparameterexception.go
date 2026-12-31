package coreexception

import "strings"

// UnsupportedParameterException is thrown when invalid parameters are sent in
// the body of the request to the platform API.
type UnsupportedParameterException struct {
	UnsupportedParameters []string
}

func NewUnsupportedParameterException(unsupportedParameters []string) *UnsupportedParameterException {
	return &UnsupportedParameterException{UnsupportedParameters: unsupportedParameters}
}

func (e *UnsupportedParameterException) Error() string {
	return "Unsupported parameters: " + strings.Join(e.UnsupportedParameters, ", ")
}

func (e *UnsupportedParameterException) GetUnsupportedParameters() []string {
	return e.UnsupportedParameters
}
