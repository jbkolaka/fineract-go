package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// MalformedJsonExceptionMapper maps MalformedJsonException to a 400 response.
type MalformedJsonExceptionMapper struct{}

func NewMalformedJsonExceptionMapper() *MalformedJsonExceptionMapper {
	return &MalformedJsonExceptionMapper{}
}

func (m *MalformedJsonExceptionMapper) ToResponse(exception error) Response {
	globalisationMessageCode := "error.msg.invalid.request.body"
	defaultUserMessage := "The JSON provided in the body of the request is invalid or missing."
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	error := coredata.APIParameterErrorGeneralError(globalisationMessageCode, defaultUserMessage)
	return NewResponse(http.StatusBadRequest, error)
}
