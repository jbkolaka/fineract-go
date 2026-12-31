package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// PlatformResourceNotFoundExceptionMapper maps
// AbstractPlatformResourceNotFoundException to a 404 response.
type PlatformResourceNotFoundExceptionMapper struct{}

func NewPlatformResourceNotFoundExceptionMapper() *PlatformResourceNotFoundExceptionMapper {
	return &PlatformResourceNotFoundExceptionMapper{}
}

func (m *PlatformResourceNotFoundExceptionMapper) ToResponse(exception *coreexception.AbstractPlatformResourceNotFoundException) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	notFoundErrorResponse := coredata.APIGlobalErrorResponseNotFound(exception.GlobalisationMessageCode,
		exception.DefaultUserMessage, exception.DefaultUserMessageArgs...)
	return NewResponse(http.StatusNotFound, notFoundErrorResponse)
}

func (m *PlatformResourceNotFoundExceptionMapper) ErrorCode() int {
	return 1001
}
