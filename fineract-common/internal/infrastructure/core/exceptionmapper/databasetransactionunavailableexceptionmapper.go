package exceptionmapper

// DatabaseTransactionUnavailableExceptionMapper is the same as
// DatabaseUnavailableExceptionMapper, for the exception Spring throws when a
// transaction cannot be started because there is no database connection (the
// write path).
type DatabaseTransactionUnavailableExceptionMapper struct{}

func NewDatabaseTransactionUnavailableExceptionMapper() *DatabaseTransactionUnavailableExceptionMapper {
	return &DatabaseTransactionUnavailableExceptionMapper{}
}

func (m *DatabaseTransactionUnavailableExceptionMapper) ToResponse(exception error) Response {
	return DatabaseUnavailableBuildResponse(exception)
}

func (m *DatabaseTransactionUnavailableExceptionMapper) ErrorCode() int {
	return DatabaseUnavailableErrorCode
}
