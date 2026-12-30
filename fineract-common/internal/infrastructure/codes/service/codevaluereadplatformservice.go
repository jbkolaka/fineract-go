package service

import codedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/data"

// CodeValueReadPlatformService reads code value records.
type CodeValueReadPlatformService interface {
	RetrieveCodeValuesByCode(code string) ([]*codedata.CodeValueData, error)
	RetrieveAllCodeValues(codeID int64) ([]*codedata.CodeValueData, error)
	RetrieveCodeValue(codeValueID int64) (*codedata.CodeValueData, error)
	RetrieveAllCodeValuesByCodeName(codeName string) ([]*codedata.CodeValueData, error)
	RetrieveCodeValueByCodeName(codeName string, codeValueID int64) (*codedata.CodeValueData, error)
}
