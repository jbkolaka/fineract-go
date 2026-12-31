package exceptionmapper

import (
	"log"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// DatabaseUnavailableSupport is the shared definition of the "database is not
// available" condition, used by the exception mappers and by the servlet filter
// and authentication entry point that run before the JAX-RS layer, so that all
// of them answer the same way (HTTP 503, Retry-After, same JSON body).
type DatabaseUnavailableSupport struct{}

const (
	DatabaseUnavailableErrorCode   = 5030
	RetryAfterHeader               = "Retry-After"
	RetryAfterSeconds              = "5"
	DatabaseUnavailableMessageCode = "error.msg.database.unavailable"
	DatabaseUnavailableMessage     = "The database is currently not available"

	maxCauseDepth = 20
)

// IsDatabaseUnavailable returns whether the exception is one of the exceptions
// the tenantContextLookup retry treats as a temporary outage.
func IsDatabaseUnavailable(t error) bool {
	// In Java: t instanceof DataAccessResourceFailureException ||
	// t instanceof CannotCreateTransactionException ||
	// t instanceof TransientDataAccessResourceException
	return isDataAccessResourceFailure(t) || isCannotCreateTransaction(t) || isTransientDataAccessResource(t)
}

// FindDatabaseUnavailable walks the cause chain and returns the first
// "database is not available" exception, or nil if there is none.
func FindDatabaseUnavailable(t error) error {
	current := t
	for depth := 0; current != nil && depth < maxCauseDepth; depth++ {
		if IsDatabaseUnavailable(current) {
			return current
		}
		cause := unwrapCause(current)
		if cause == current {
			return nil
		}
		current = cause
	}
	return nil
}

// ErrorResponse returns the 503 error response body.
func ErrorResponse() *coredata.APIGlobalErrorResponse {
	return coredata.APIGlobalErrorResponseServiceUnavailable(DatabaseUnavailableMessageCode, DatabaseUnavailableMessage)
}

// RootCauseMessage returns the root cause message.
func RootCauseMessage(t error) string {
	root := t
	for {
		cause := unwrapCause(root)
		if cause == nil || cause == root {
			break
		}
		root = cause
	}
	return root.Error()
}

// WriteServiceUnavailable writes the same answer as the JAX-RS exception mappers
// (HTTP 503, Retry-After, JSON error body) for code that runs before the JAX-RS
// layer. The caller must have checked that the response is not committed yet.
func WriteServiceUnavailable(response HTTPResponseWriter, cause error) error {
	log.Printf("warn: The database is not available: %s", RootCauseMessage(cause))
	log.Printf("debug: Database unavailable: %v", cause)
	response.ResetBuffer()
	response.SetStatus(503)
	response.SetHeader(RetryAfterHeader, RetryAfterSeconds)
	response.SetContentType("application/json")
	response.SetCharacterEncoding("UTF-8")
	jsonBody, _ := ErrorResponse().ToJSON()
	_, err := response.Write([]byte(jsonBody))
	return err
}

func unwrapCause(err error) error {
	if unwrapper, ok := err.(interface{ Unwrap() error }); ok {
		return unwrapper.Unwrap()
	}
	return nil
}

// Placeholders for the framework-specific exception classification.
func isDataAccessResourceFailure(t error) bool   { return false }
func isCannotCreateTransaction(t error) bool     { return false }
func isTransientDataAccessResource(t error) bool { return false }
