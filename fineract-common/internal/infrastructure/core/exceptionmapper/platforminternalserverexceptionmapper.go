package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// PlatformInternalServerExceptionMapper maps PlatformInternalServerException to
// a 500 response.
type PlatformInternalServerExceptionMapper struct{}

func NewPlatformInternalServerExceptionMapper() *PlatformInternalServerExceptionMapper {
	return &PlatformInternalServerExceptionMapper{}
}

func (m *PlatformInternalServerExceptionMapper) ToResponse(exception *coreexception.PlatformInternalServerException) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	notFoundErrorResponse := coredata.APIGlobalErrorResponseServerSideError(exception.GlobalisationMessageCode,
		exception.DefaultUserMessage, exception.DefaultUserMessageArgs...)
	return NewResponse(http.StatusInternalServerError, notFoundErrorResponse)
}

func (m *PlatformInternalServerExceptionMapper) ErrorCode() int {
	return 5001
}
