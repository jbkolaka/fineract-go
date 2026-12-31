package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// InvalidInstanceTypeMethodExceptionMapper maps
// InvalidInstanceTypeMethodException to a 405 response.
type InvalidInstanceTypeMethodExceptionMapper struct{}

func NewInvalidInstanceTypeMethodExceptionMapper() *InvalidInstanceTypeMethodExceptionMapper {
	return &InvalidInstanceTypeMethodExceptionMapper{}
}

func (m *InvalidInstanceTypeMethodExceptionMapper) ToResponse(exception InvalidInstanceTypeMethodException) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	errorResponse := coredata.APIGlobalErrorResponseInvalidInstanceTypeMethod(exception.Method())
	return NewResponse(http.StatusMethodNotAllowed, errorResponse)
}
