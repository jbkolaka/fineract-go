package service

import codedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/data"

// CodeReadPlatformService reads code records.
type CodeReadPlatformService interface {
	RetrieveAllCodes() ([]*codedata.CodeData, error)
	RetrieveCode(codeID int64) (*codedata.CodeData, error)
	RetrieveCodeByName(codeName string) (*codedata.CodeData, error)
}
