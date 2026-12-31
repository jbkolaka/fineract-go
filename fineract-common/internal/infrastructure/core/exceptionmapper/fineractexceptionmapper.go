package exceptionmapper

// FineractExceptionMapper is implemented by exception mappers that carry an
// error code.
type FineractExceptionMapper interface {
	ErrorCode() int
}
