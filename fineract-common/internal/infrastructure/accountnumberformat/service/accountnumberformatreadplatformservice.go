package service

import (
	accountnumberformatdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/data"
	accountnumberformatdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/domain"
)

// AccountNumberFormatReadPlatformService reads account number formats.
type AccountNumberFormatReadPlatformService interface {
	GetAllAccountNumberFormats() ([]*accountnumberformatdata.AccountNumberFormatData, error)
	GetAccountNumberFormat(id int64) (*accountnumberformatdata.AccountNumberFormatData, error)
	RetrieveTemplate(entityAccountTypeForTemplate *accountnumberformatdomain.EntityAccountType) (*accountnumberformatdata.AccountNumberFormatData, error)
}
