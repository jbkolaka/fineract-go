package exceptionmapper

import (
	"log"
	"net/http"
)

// DatabaseUnavailableExceptionMapper answers HTTP 503 with Retry-After when no
// database connection could be obtained, instead of a generic HTTP 500.
type DatabaseUnavailableExceptionMapper struct{}

func NewDatabaseUnavailableExceptionMapper() *DatabaseUnavailableExceptionMapper {
	return &DatabaseUnavailableExceptionMapper{}
}

func (m *DatabaseUnavailableExceptionMapper) ToResponse(exception error) Response {
	return DatabaseUnavailableBuildResponse(exception)
}

// DatabaseUnavailableBuildResponse builds the 503 response for database-unavailable errors.
func DatabaseUnavailableBuildResponse(exception error) Response {
	log.Printf("warn: The database is not available: %s", RootCauseMessage(exception))
	log.Printf("debug: Database unavailable: %v", exception)
	headers := map[string]string{RetryAfterHeader: RetryAfterSeconds}
	return NewResponseWithHeaders(http.StatusServiceUnavailable, ErrorResponse(), headers)
}

func (m *DatabaseUnavailableExceptionMapper) ErrorCode() int {
	return DatabaseUnavailableErrorCode
}
