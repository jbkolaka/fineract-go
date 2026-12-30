package service

import codedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/data"

type CodeValueReadPlatformService interface {
	RetrieveAllCodeValues(codeID int64) ([]*codedata.CodeValueData, error)
	RetrieveCodeValue(codeValueID int64) (*codedata.CodeValueData, error)
	RetrieveAllCodeValuesByCodeName(codeName string) ([]*codedata.CodeValueData, error)
	RetrieveCodeValueByCodeName(codeName string, codeValueID int64) (*codedata.CodeValueData, error)
}
