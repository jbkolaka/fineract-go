package exceptionmapper

// DatabaseTransientResourceUnavailableExceptionMapper is the same as
// DatabaseUnavailableExceptionMapper, for the exception Spring throws when the
// database is temporarily unavailable.
type DatabaseTransientResourceUnavailableExceptionMapper struct{}

func NewDatabaseTransientResourceUnavailableExceptionMapper() *DatabaseTransientResourceUnavailableExceptionMapper {
	return &DatabaseTransientResourceUnavailableExceptionMapper{}
}

func (m *DatabaseTransientResourceUnavailableExceptionMapper) ToResponse(exception error) Response {
	return DatabaseUnavailableBuildResponse(exception)
}

func (m *DatabaseTransientResourceUnavailableExceptionMapper) ErrorCode() int {
	return DatabaseUnavailableErrorCode
}
