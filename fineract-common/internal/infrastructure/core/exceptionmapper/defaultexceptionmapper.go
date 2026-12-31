package exceptionmapper

import (
	"log"
	"net/http"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// DefaultExceptionMapper maps RuntimeException to a 500 response.
type DefaultExceptionMapper struct{}

func NewDefaultExceptionMapper() *DefaultExceptionMapper {
	return &DefaultExceptionMapper{}
}

func (m *DefaultExceptionMapper) ErrorCode() int {
	return 9999
}

func (m *DefaultExceptionMapper) ToResponse(exception error) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	message := exception.Error()
	if message == "" {
		message = "No error message available"
	}
	return NewResponse(http.StatusInternalServerError, map[string]string{"Exception": message})
}
