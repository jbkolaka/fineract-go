package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// InvalidJsonExceptionMapper maps InvalidJsonException to a 400 response.
type InvalidJsonExceptionMapper struct{}

func NewInvalidJsonExceptionMapper() *InvalidJsonExceptionMapper {
	return &InvalidJsonExceptionMapper{}
}

func (m *InvalidJsonExceptionMapper) ToResponse(exception error) Response {
	globalisationMessageCode := "error.msg.invalid.request.body"
	defaultUserMessage := "The JSON provided in the body of the request is invalid or missing."
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	error := coredata.APIParameterErrorGeneralError(globalisationMessageCode, defaultUserMessage)
	return NewResponse(http.StatusBadRequest, error)
}
