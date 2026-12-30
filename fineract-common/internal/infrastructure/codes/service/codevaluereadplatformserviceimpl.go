package service

import (
	codedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/data"
	codedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/domain"
	codeexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/exception"
	codemapper "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/mapper"
	securityservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/security/service"
	q "github.com/jbkolaka/fineract-go/fineract-common/query"
)

// CodeValueReadPlatformServiceImpl implements CodeValueReadPlatformService using
// QueryDSL.
type CodeValueReadPlatformServiceImpl struct {
	queryFactory        *q.SQLQueryFactory
	context             securityservice.PlatformSecurityContext
	codeValueRepository codedomain.CodeValueRepository
	codeValueMapper     *codemapper.CodeValueMapper

	code *q.QMCode
	cv   *q.QMCodeValue
}

func NewCodeValueReadPlatformServiceImpl(
	queryFactory *q.SQLQueryFactory,
	context securityservice.PlatformSecurityContext,
	codeValueRepository codedomain.CodeValueRepository,
	codeValueMapper *codemapper.CodeValueMapper,
) *CodeValueReadPlatformServiceImpl {
	return &CodeValueReadPlatformServiceImpl{
		queryFactory:        queryFactory,
		context:             context,
		codeValueRepository: codeValueRepository,
		codeValueMapper:     codeValueMapper,
		code:                q.NewQMCode("c"),
		cv:                  q.NewQMCodeValue("cv"),
	}
}

var _ CodeValueReadPlatformService = (*CodeValueReadPlatformServiceImpl)(nil)

// RetrieveCodeValuesByCode retrieves active code values for the given code
// name, ordered by position.
//
// In Java this is annotated with @Cacheable(value = "code_values", key = ...).
// Go has no annotation-based caching; the cache is applied by the caller or a
// cache middleware/wrapper, so it is not represented here.
func (s *CodeValueReadPlatformServiceImpl) RetrieveCodeValuesByCode(code string) ([]*codedata.CodeValueData, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	rows, err := s.queryFactory.
		Select(s.cv.ID, s.cv.CodeValue, s.cv.CodeDescription, s.cv.OrderPosition, s.cv.IsActive, s.cv.IsMandatory).
		From(s.cv).
		InnerJoin(s.code).On(s.cv.CodeID.Eq(s.code.ID)).
		Where(s.code.CodeName.Like(code), s.cv.IsActive.IsTrue()).
		OrderBy(s.cv.OrderPosition.Asc()).
		Fetch()
	if err != nil {
		return nil, err
	}
	result := make([]*codedata.CodeValueData, 0, len(rows))
	for _, row := range rows {
		result = append(result, codeValueDataFromRow(row, s.cv))
	}
	return result, nil
}

// RetrieveAllCodeValues retrieves all code values for the given code id,
// ordered by position.
func (s *CodeValueReadPlatformServiceImpl) RetrieveAllCodeValues(codeID int64) ([]*codedata.CodeValueData, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	rows, err := s.queryFactory.
		Select(s.cv.ID, s.cv.CodeValue, s.cv.CodeDescription, s.cv.OrderPosition, s.cv.IsActive, s.cv.IsMandatory).
		From(s.cv).
		InnerJoin(s.code).On(s.cv.CodeID.Eq(s.code.ID)).
		Where(s.code.ID.Eq(codeID)).
		OrderBy(s.cv.OrderPosition.Asc()).
		Fetch()
	if err != nil {
		return nil, err
	}
	result := make([]*codedata.CodeValueData, 0, len(rows))
	for _, row := range rows {
		result = append(result, codeValueDataFromRow(row, s.cv))
	}
	return result, nil
}

// RetrieveCodeValue retrieves a single code value by its id.
func (s *CodeValueReadPlatformServiceImpl) RetrieveCodeValue(codeValueID int64) (*codedata.CodeValueData, error) {
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}

	// returns nil if nothing found does not throw.
	result, err := s.queryFactory.
		Select(s.cv.ID, s.cv.CodeValue, s.cv.CodeDescription, s.cv.OrderPosition, s.cv.IsActive, s.cv.IsMandatory).
		From(s.cv).
		InnerJoin(s.code).On(s.cv.CodeID.Eq(s.code.ID)).
		Where(s.cv.ID.Eq(codeValueID)).
		FetchOne()
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, codeexception.NewCodeValueNotFoundExceptionByID(codeValueID)
	}

	id := rowInt64(result.Get(s.cv.ID))
	position := int(rowInt64(result.Get(s.cv.OrderPosition)))
	description := rowString(result.Get(s.cv.CodeDescription))
	active := rowBool(result.Get(s.cv.IsActive))
	mandatory := rowBool(result.Get(s.cv.IsMandatory))
	return &codedata.CodeValueData{
		ID:          &id,
		Name:        rowString(result.Get(s.cv.CodeValue)),
		Description: &description,
		Position:    &position,
		Active:      &active,
		Mandatory:   &mandatory,
	}, nil
}

// RetrieveAllCodeValuesByCodeName retrieves all code values for the given code
// name.
func (s *CodeValueReadPlatformServiceImpl) RetrieveAllCodeValuesByCodeName(codeName string) ([]*codedata.CodeValueData, error) {
	// TODO: review whether it is needed.
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}
	codeValues, err := s.codeValueRepository.FindByCodeName(codeName)
	if err != nil {
		return nil, err
	}
	return s.codeValueMapper.MapList(codeValues), nil
}

// RetrieveCodeValueByCodeName retrieves a single code value by code name and
// code value id.
func (s *CodeValueReadPlatformServiceImpl) RetrieveCodeValueByCodeName(codeName string, codeValueID int64) (*codedata.CodeValueData, error) {
	// TODO: review whether it is needed.
	if _, err := s.context.AuthenticatedUser(); err != nil {
		return nil, err
	}
	codeValue, err := s.codeValueRepository.FindByCodeNameAndID(codeName, codeValueID)
	if err != nil {
		return nil, err
	}
	codeValueData := s.codeValueMapper.Map(codeValue)
	if codeValueData == nil {
		return nil, codeexception.NewCodeValueNotFoundExceptionByCodeNameAndID(codeName, codeValueID)
	}
	return codeValueData, nil
}

func codeValueDataFromRow(row *q.Row, cv *q.QMCodeValue) *codedata.CodeValueData {
	id := rowInt64(row.Get(cv.ID))
	name := rowString(row.Get(cv.CodeValue))
	description := rowString(row.Get(cv.CodeDescription))
	position := int(rowInt64(row.Get(cv.OrderPosition)))
	isActive := rowBool(row.Get(cv.IsActive))
	mandatory := rowBool(row.Get(cv.IsMandatory))
	return codedata.CodeValueDataInstance(&id, name, &description, &position, isActive, mandatory)
}

func rowInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case int32:
		return int64(x)
	case float64:
		return int64(x)
	}
	return 0
}

func rowString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func rowBool(v any) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	return false
}
