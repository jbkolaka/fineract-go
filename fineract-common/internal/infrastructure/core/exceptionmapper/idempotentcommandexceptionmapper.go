package exceptionmapper

import (
	"log"
	"net/http"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// IdempotentCommandExceptionMapper maps AbstractIdempotentCommandException to
// an HTTP response.
type IdempotentCommandExceptionMapper struct{}

func NewIdempotentCommandExceptionMapper() *IdempotentCommandExceptionMapper {
	return &IdempotentCommandExceptionMapper{}
}

func (m *IdempotentCommandExceptionMapper) ToResponse(exception *coreexception.AbstractIdempotentCommandException) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	var status *int
	if pse, ok := exception.AsIdempotentCommandProcessSucceedException(); ok {
		statusCode := pse.GetStatusCode()
		if statusCode == nil {
			s := http.StatusOK
			status = &s
		} else {
			status = statusCode
		}
	}
	if _, ok := exception.AsIdempotentCommandProcessUnderProcessingException(); ok {
		s := 425
		status = &s
	} else if pfe, ok := exception.AsIdempotentCommandProcessFailedException(); ok {
		s := pfe.GetStatusCode()
		status = &s
	}
	if status == nil {
		s := http.StatusInternalServerError
		status = &s
	}
	headers := map[string]string{coreexception.IdempotentCacheHeader: "true"}
	return NewResponseWithHeaders(*status, exception.Response, headers)
}

func (m *IdempotentCommandExceptionMapper) ErrorCode() int {
	return 4209
}
