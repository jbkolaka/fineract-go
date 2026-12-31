package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// UnsupportedParameterExceptionMapper maps UnsupportedParameterException to a
// 400 response.
type UnsupportedParameterExceptionMapper struct{}

func NewUnsupportedParameterExceptionMapper() *UnsupportedParameterExceptionMapper {
	return &UnsupportedParameterExceptionMapper{}
}

func (m *UnsupportedParameterExceptionMapper) ToResponse(exception *coreexception.UnsupportedParameterException) Response {
	errors := make([]*coredata.APIParameterError, 0, len(exception.GetUnsupportedParameters()))

	for _, parameterName := range exception.GetUnsupportedParameters() {
		validationErrorCode := "error.msg.parameter.unsupported"
		defaultEnglishMessage := "The parameter " + parameterName + " is not supported."
		error := coredata.APIParameterErrorParameterErrorSimple(validationErrorCode, defaultEnglishMessage,
			parameterName, parameterName)
		errors = append(errors, error)
	}
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))

	invalidParameterError := coredata.APIGlobalErrorResponseBadClientRequest(
		"validation.msg.validation.errors.exist", "Validation errors exist.", errors)

	return NewResponse(http.StatusBadRequest, invalidParameterError)
}

func (m *UnsupportedParameterExceptionMapper) ErrorCode() int {
	return 2001
}
