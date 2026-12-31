package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// UnrecognizedQueryParamExceptionMapper maps UnrecognizedQueryParamException to
// a 400 response.
type UnrecognizedQueryParamExceptionMapper struct{}

func NewUnrecognizedQueryParamExceptionMapper() *UnrecognizedQueryParamExceptionMapper {
	return &UnrecognizedQueryParamExceptionMapper{}
}

func (m *UnrecognizedQueryParamExceptionMapper) ToResponse(exception *coreexception.UnrecognizedQueryParamException) Response {
	parameterName := exception.GetQueryParamKey()
	parameterValue := exception.GetQueryParamValue()

	validationErrorCode := "error.msg.query.parameter.value.unsupported"
	defaultEnglishMessage := "The query parameter " + parameterName + " has an unsupported value of: " + parameterValue
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))

	error := coredata.APIParameterErrorParameterErrorSimple(validationErrorCode, defaultEnglishMessage,
		parameterName, parameterName, parameterValue, exception.GetSupportedParams())

	errors := []*coredata.APIParameterError{error}

	invalidParameterError := coredata.APIGlobalErrorResponseBadClientRequest(
		"validation.msg.validation.errors.exist", "Validation errors exist.", errors)

	return NewResponse(http.StatusBadRequest, invalidParameterError)
}
