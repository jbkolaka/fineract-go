package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// ExternalAssetOwnersWriteService writes external asset owner transfers.
type ExternalAssetOwnersWriteService interface {
	IntermediarySaleLoanByLoanID(jsonCommand *api.JsonCommand) (*data.CommandProcessingResult, error)
	SaleLoanByLoanID(command *api.JsonCommand) (*data.CommandProcessingResult, error)
	BuybackLoanByLoanID(command *api.JsonCommand) (*data.CommandProcessingResult, error)
	CancelTransactionByID(command *api.JsonCommand) (*data.CommandProcessingResult, error)
	CreateExternalAssetOwner(command *api.JsonCommand) (*data.CommandProcessingResult, error)
}
