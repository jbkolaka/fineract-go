package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// UnsupporterOperationExceptionMapper maps UnsupportedOperationException to a
// 501 response.
type UnsupporterOperationExceptionMapper struct{}

func NewUnsupporterOperationExceptionMapper() *UnsupporterOperationExceptionMapper {
	return &UnsupporterOperationExceptionMapper{}
}

func (m *UnsupporterOperationExceptionMapper) ToResponse(exception error) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	notFoundErrorResponse := coredata.APIGlobalErrorResponseNotImplemented("not.implemented", exception.Error())
	return NewResponse(http.StatusNotImplemented, notFoundErrorResponse)
}

func (m *UnsupporterOperationExceptionMapper) ErrorCode() int {
	return 5010
}
