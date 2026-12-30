package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// AccountNumberFormatWritePlatformService writes account number formats.
type AccountNumberFormatWritePlatformService interface {
	CreateAccountNumberFormat(command *api.JsonCommand) (*data.CommandProcessingResult, error)
	UpdateAccountNumberFormat(accountNumberFormatID int64, command *api.JsonCommand) (*data.CommandProcessingResult, error)
	DeleteAccountNumberFormat(accountNumberFormatID int64) (*data.CommandProcessingResult, error)
}
