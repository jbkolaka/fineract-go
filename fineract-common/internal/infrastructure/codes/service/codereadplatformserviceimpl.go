package service

import (
	codedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/data"
	codeexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/exception"
	securityservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/security/service"
	q "github.com/jbkolaka/fineract-go/fineract-common/query"
)

// CodeReadPlatformServiceImpl implements CodeReadPlatformService using QueryDSL.
type CodeReadPlatformServiceImpl struct {
	context      securityservice.PlatformSecurityContext
	queryFactory *q.SQLQueryFactory
}

func NewCodeReadPlatformServiceImpl(
	context securityservice.PlatformSecurityContext,
	queryFactory *q.SQLQueryFactory,
) *CodeReadPlatformServiceImpl {
	return &CodeReadPlatformServiceImpl{
		context:      context,
		queryFactory: queryFactory,
	}
}

var _ CodeReadPlatformService = (*CodeReadPlatformServiceImpl)(nil)

// RetrieveAllCodes retrieves all codes, ordered by name.
//
// In Java this is annotated with @Cacheable(value = "codes", key = ...).
// Go has no annotation-based caching; the cache is applied by the caller or a
// cache middleware/wrapper, so it is not represented here.
func (s *CodeReadPlatformServiceImpl) RetrieveAllCodes() ([]*codedata.CodeData, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	rows, err := s.queryFactory.
		Select(q.MCode.ID, q.MCode.CodeName, q.MCode.IsSystemDefined).
		From(q.MCode).
		OrderBy(q.MCode.CodeName.Asc()).
		Fetch()
	if err != nil {
		return nil, err
	}
	result := make([]*codedata.CodeData, 0, len(rows))
	for _, row := range rows {
		id := rowInt64(row.Get(q.MCode.ID))
		systemDefined := rowBool(row.Get(q.MCode.IsSystemDefined))
		result = append(result, codedata.CodeDataInstance(&id, rowString(row.Get(q.MCode.CodeName)), systemDefined))
	}
	return result, nil
}

// RetrieveCode retrieves a single code by its id.
func (s *CodeReadPlatformServiceImpl) RetrieveCode(codeID int64) (*codedata.CodeData, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	row, err := s.queryFactory.
		Select(q.MCode.ID, q.MCode.CodeName, q.MCode.IsSystemDefined).
		From(q.MCode).
		Where(q.MCode.ID.Eq(codeID)).
		FetchOne()
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, codeexception.NewCodeNotFoundExceptionByID(codeID)
	}

	id := rowInt64(row.Get(q.MCode.ID))
	systemDefined := rowBool(row.Get(q.MCode.IsSystemDefined))
	return codedata.CodeDataInstance(&id, rowString(row.Get(q.MCode.CodeName)), systemDefined), nil
}

// RetrieveCodeByName retrieves a single code by its name.
func (s *CodeReadPlatformServiceImpl) RetrieveCodeByName(codeName string) (*codedata.CodeData, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}
	row, err := s.queryFactory.
		Select(q.MCode.ID, q.MCode.CodeName, q.MCode.IsSystemDefined).
		From(q.MCode).
		Where(q.MCode.CodeName.Eq(codeName)).
		FetchOne()
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, codeexception.NewCodeNotFoundExceptionByName(codeName)
	}
	id := rowInt64(row.Get(q.MCode.ID))
	systemDefined := rowBool(row.Get(q.MCode.IsSystemDefined))
	return codedata.CodeDataInstance(&id, rowString(row.Get(q.MCode.CodeName)), systemDefined), nil
}
