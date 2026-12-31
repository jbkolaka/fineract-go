package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// PlatformServiceUnavailableExceptionMapper maps
// AbstractPlatformServiceUnavailableException to a 503 response.
type PlatformServiceUnavailableExceptionMapper struct{}

func NewPlatformServiceUnavailableExceptionMapper() *PlatformServiceUnavailableExceptionMapper {
	return &PlatformServiceUnavailableExceptionMapper{}
}

func (m *PlatformServiceUnavailableExceptionMapper) ToResponse(exception *coreexception.AbstractPlatformServiceUnavailableException) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	serviceUnavailableExceptionResponse := coredata.APIGlobalErrorResponseServiceUnavailable(
		exception.GlobalisationMessageCode, exception.DefaultUserMessage, exception.DefaultUserMessageArgs...)
	return NewResponse(http.StatusServiceUnavailable, serviceUnavailableExceptionResponse)
}
