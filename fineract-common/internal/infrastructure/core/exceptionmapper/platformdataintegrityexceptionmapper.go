package exceptionmapper

import (
	"log"
	"net/http"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// PlatformDataIntegrityExceptionMapper maps PlatformDataIntegrityException to a
// 403 response.
type PlatformDataIntegrityExceptionMapper struct{}

func NewPlatformDataIntegrityExceptionMapper() *PlatformDataIntegrityExceptionMapper {
	return &PlatformDataIntegrityExceptionMapper{}
}

func (m *PlatformDataIntegrityExceptionMapper) ToResponse(exception *coreexception.PlatformDataIntegrityException) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	parameterName := ""
	if exception.ParameterName != nil {
		parameterName = *exception.ParameterName
	}
	dataIntegrityError := coredata.APIGlobalErrorResponseDataIntegrityError(exception.GlobalisationMessageCode,
		exception.DefaultUserMessage, parameterName, exception.DefaultUserMessageArgs...)
	return NewResponse(http.StatusForbidden, dataIntegrityError)
}

func (m *PlatformDataIntegrityExceptionMapper) ErrorCode() int {
	return 3001
}
