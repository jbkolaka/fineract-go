package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// PlatformRequestBodyItemLimitValidationExceptionMapper maps
// PlatformRequestBodyItemLimitValidationException to a 400 response.
type PlatformRequestBodyItemLimitValidationExceptionMapper struct{}

func NewPlatformRequestBodyItemLimitValidationExceptionMapper() *PlatformRequestBodyItemLimitValidationExceptionMapper {
	return &PlatformRequestBodyItemLimitValidationExceptionMapper{}
}

func (m *PlatformRequestBodyItemLimitValidationExceptionMapper) ToResponse(exception error) Response {
	globalisationMessage := "error.msg.validation.request.body.item.limit.validation"
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	badRequestErrorResponse := coredata.APIGlobalErrorResponseBadClientRequestSimple(globalisationMessage, exception.Error())
	return NewResponse(http.StatusBadRequest, badRequestErrorResponse)
}
