package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// PlatformApiDataValidationExceptionMapper maps PlatformApiDataValidationException
// to a 400 response.
type PlatformApiDataValidationExceptionMapper struct{}

func NewPlatformApiDataValidationExceptionMapper() *PlatformApiDataValidationExceptionMapper {
	return &PlatformApiDataValidationExceptionMapper{}
}

func (m *PlatformApiDataValidationExceptionMapper) ToResponse(exception *coreexception.PlatformAPIDataValidationException) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	dataValidationErrorResponse := coredata.APIGlobalErrorResponseBadClientRequest(
		exception.GlobalisationMessageCode, exception.DefaultUserMessage, exception.Errors)
	return NewResponse(http.StatusBadRequest, dataValidationErrorResponse)
}

func (m *PlatformApiDataValidationExceptionMapper) ErrorCode() int {
	return 2002
}
