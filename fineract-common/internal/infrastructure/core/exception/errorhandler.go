package coreexception

import (
	"encoding/json"
	"log"
	"reflect"
	"strings"

	batchdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/batch/domain"
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// PessimisticLockingFailureCode enumerates SQL state codes that indicate a
// pessimistic locking failure.
type pessimisticLockingFailureCode struct {
	code     string
	messages []string
}

var (
	pessimisticLockingFailureCodeRollback = pessimisticLockingFailureCode{code: "40"} // Transaction rollback
	pessimisticLockingFailureCodeDeadlock = pessimisticLockingFailureCode{code: "60"} // Oracle: deadlock
	pessimisticLockingFailureCodeHY00     = pessimisticLockingFailureCode{
		code:     "HY",
		messages: []string{"Lock wait timeout exceeded", "Record has changed since last read"},
	}
)

var allPessimisticLockingFailureCodes = []pessimisticLockingFailureCode{
	pessimisticLockingFailureCodeRollback,
	pessimisticLockingFailureCodeDeadlock,
	pessimisticLockingFailureCodeHY00,
}

// matchPessimisticLockingFailure returns the root cause if it is an SQLException
// matching one of the pessimistic locking failure codes, else nil.
func matchPessimisticLockingFailure(t error) error {
	rootCause := findRootCause(t)
	sqlState, message, ok := sqlExceptionInfo(rootCause)
	if !ok {
		return nil
	}
	for _, code := range allPessimisticLockingFailureCodes {
		if code.matches(sqlState, message) {
			return rootCause
		}
	}
	return nil
}

func (c pessimisticLockingFailureCode) matches(sqlState, message string) bool {
	if sqlState == "" || !strings.HasPrefix(sqlState, c.code) {
		return false
	}
	if len(c.messages) == 0 {
		return true
	}
	if message == "" {
		return false
	}
	for _, m := range c.messages {
		if strings.Contains(message, m) {
			return true
		}
	}
	return false
}

// ErrorHandler provides an Error Handler method that returns an object of type
// ErrorInfo to the CommandStrategy which raised the exception. This class uses
// various exception types to check the kind of exception raised and provide
// appropriate status and error codes for each one of the raised exception.
type ErrorHandler struct {
	ctx                    ApplicationContext
	defaultExceptionMapper *DefaultExceptionMapper
}

func NewErrorHandler(ctx ApplicationContext, defaultExceptionMapper *DefaultExceptionMapper) *ErrorHandler {
	return &ErrorHandler{
		ctx:                    ctx,
		defaultExceptionMapper: defaultExceptionMapper,
	}
}

// FindMostSpecificExceptionHandler finds the most specific exception mapper for
// the given exception.
//
// In Java this walks the exception class hierarchy looking for a bean whose
// ExceptionMapper generic matches the exception class, preferring mappers that
// also implement FineractExceptionMapper. Go has no Spring bean-type lookup or
// generic bean registration — the Go equivalent is an error-mapper registry
// keyed by error type, with the most specific match winning.
func (h *ErrorHandler) FindMostSpecificExceptionHandler(exception error) ExceptionMapper {
	// In Go, look up the mapper for the concrete error type, then walk the
	// embedded error types (Unwrap chain) if no exact match, falling back to the
	// default mapper.
	return h.defaultExceptionMapper
}

// Handle maps the exception to an ErrorInfo.
func (h *ErrorHandler) Handle(exception error) *batchdomain.ErrorInfo {
	exceptionMapper := h.FindMostSpecificExceptionHandler(exception)
	response := exceptionMapper.ToResponse(exception)
	headers := response.Headers()
	var batchHeaders map[batchdomain.Header]struct{}
	if headers != nil {
		batchHeaders = make(map[batchdomain.Header]struct{}, len(headers))
		for key := range headers {
			batchHeaders[batchdomain.NewHeader(key, response.HeaderString(key))] = struct{}{}
		}
	}
	var errorCode *int
	if fineractMapper, ok := exceptionMapper.(FineractExceptionMapper); ok {
		code := fineractMapper.ErrorCode()
		errorCode = &code
	}
	msg := response.Entity()
	var message string
	if s, ok := msg.(string); ok {
		message = s
	} else {
		b, _ := json.Marshal(msg)
		message = string(b)
	}
	return batchdomain.NewErrorInfo(response.Status(), errorCode, message, batchHeaders)
}

// GetMappable converts a thrown error to a platform RuntimeException.
func GetMappable(thr error) error {
	return GetMappableFull(thr, "", "", "", nil)
}

// GetMappableWithMessage converts a thrown error to a platform RuntimeException
// with the given message code and default message.
func GetMappableWithMessage(thr error, msgCode, defaultMsg string) error {
	return GetMappableFull(thr, msgCode, defaultMsg, "", nil)
}

// GetMappableFull converts a thrown error to a platform RuntimeException with
// the given message code, default message, parameter name and message args.
func GetMappableFull(t error, msgCode, defaultMsg, param string, defaultMsgArgs ...interface{}) error {
	if re := t; databaseUnavailableSupportIsDatabaseUnavailable(re) {
		return re // keep it mappable to HTTP 503, not a data integrity error
	}
	msg := defaultMsg
	if msg == "" {
		msg = t.Error()
	}
	codePfx := "error.msg"
	if param != "" {
		codePfx += "." + param
	}
	var args []interface{}
	if defaultMsgArgs == nil {
		args = []interface{}{t}
	} else {
		args = defaultMsgArgs
	}

	if cause := matchPessimisticLockingFailure(t); cause != nil {
		return NewPessimisticLockingFailureException(msg, cause) // deadlock
	}
	if nre, ok := t.(NestedRuntimeException); ok {
		cause := nre.MostSpecificCause()
		if defaultMsg == "" {
			msg = cause.Error()
		}
		if _, isNonTransient := nre.(NonTransientDataAccessException); isNonTransient {
			if msgCode == "" {
				msgCode = codePfx + ".data.integrity.issue"
			}
			log.Printf("warn: Handled exception is: %v", nre)
			return NewPlatformDataIntegrityExceptionWithParam(msgCode, msg, param, args...)
		}
		if isOptimisticLockException(cause) {
			return cause
		}
	}
	if isValidationException(t) {
		if msgCode == "" {
			msgCode = codePfx + ".validation.error"
		}
		return NewPlatformAPIDataValidationException([]*coredata.APIParameterError{
			coredata.APIParameterErrorParameterError(msgCode, msg, param, args...),
		})
	}
	if isOptimisticLockException(t) {
		return t
	}
	if isPersistenceException(t) {
		if msgCode == "" {
			msgCode = codePfx + ".persistence.error"
		}
		return NewPlatformDataIntegrityExceptionWithParam(msgCode, msg, param, args...)
	}
	if isAuthenticationException(t) {
		if msgCode == "" {
			msgCode = codePfx + ".authentication.error"
		}
		return NewPlatformDataIntegrityExceptionWithParam(msgCode, msg, param, args...)
	}
	if isParseException(t) {
		if msgCode == "" {
			msgCode = codePfx + ".parse.error"
		}
		return NewPlatformDataIntegrityExceptionWithParam(msgCode, msg, param, args...)
	}
	return t
}

// FindMostSpecificException walks to the root cause.
func FindMostSpecificException(exception error) error {
	mostSpecificException := exception
	for {
		unwrapped := unwrapCause(mostSpecificException)
		if unwrapped == nil {
			break
		}
		mostSpecificException = unwrapped
	}
	return mostSpecificException
}

func findRootCause(t error) error {
	return FindMostSpecificException(t)
}

// unwrapCause returns the cause of the error if it supports Unwrap.
func unwrapCause(err error) error {
	if unwrapper, ok := err.(interface{ Unwrap() error }); ok {
		return unwrapper.Unwrap()
	}
	return nil
}

// Placeholders for the framework-specific error classification. Replace these
// with checks against your Go error types (via errors.As / type assertions).

func sqlExceptionInfo(err error) (sqlState, message string, ok bool) {
	// Java: rootCause instanceof SQLException sqle -> sqle.getSQLState(), sqle.getMessage()
	// Go: check for a driver-specific error type (e.g. *pgconn.PgError, *mysql.MySQLError)
	if sqlErr, isSQL := err.(interface {
		SQLState() string
		Message() string
	}); isSQL {
		return sqlErr.SQLState(), sqlErr.Message(), true
	}
	return "", "", false
}

func databaseUnavailableSupportIsDatabaseUnavailable(err error) bool {
	// Java: DatabaseUnavailableSupport.isDatabaseUnavailable(re)
	// Go: check for connection-refused / database-unavailable error types
	return false
}

func isOptimisticLockException(err error) bool {
	// Java: instanceof OptimisticLockException (EclipseLink or JPA)
	return false
}

func isValidationException(err error) bool {
	// Java: instanceof net.fortuna.ical4j.validate.ValidationException
	return false
}

func isPersistenceException(err error) bool {
	// Java: instanceof jakarta.persistence.PersistenceException
	return false
}

func isAuthenticationException(err error) bool {
	// Java: instanceof javax.naming.AuthenticationException
	return false
}

func isParseException(err error) bool {
	// Java: instanceof java.text.ParseException
	return false
}

// Placeholders for the framework-specific types referenced above.

type ApplicationContext interface {
	GetBeanNamesForType(t reflect.Type) []string
	GetBean(name string) interface{}
}

type ExceptionMapper interface {
	ToResponse(exception error) Response
}

type FineractExceptionMapper interface {
	ExceptionMapper
	ErrorCode() int
}

type Response interface {
	Status() int
	Headers() map[string][]string
	HeaderString(name string) string
	Entity() interface{}
}

type DefaultExceptionMapper struct{}

func (m *DefaultExceptionMapper) ToResponse(exception error) Response { return nil }

type NestedRuntimeException interface {
	error
	MostSpecificCause() error
}

type NonTransientDataAccessException interface {
	NestedRuntimeException
}

type PessimisticLockingFailureException struct {
	message string
	cause   error
}

func NewPessimisticLockingFailureException(message string, cause error) *PessimisticLockingFailureException {
	return &PessimisticLockingFailureException{message: message, cause: cause}
}

func (e *PessimisticLockingFailureException) Error() string { return e.message }
func (e *PessimisticLockingFailureException) Unwrap() error { return e.cause }
