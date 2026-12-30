package handler

import (
	accountnumberformatservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/handler"
)

// CreateAccountNumberFormatCommandHandler handles the CREATE command for
// ACCOUNTNUMBERFORMAT.
type CreateAccountNumberFormatCommandHandler struct {
	accountNumberFormatWritePlatformService accountnumberformatservice.AccountNumberFormatWritePlatformService
}

func NewCreateAccountNumberFormatCommandHandler(
	accountNumberFormatWritePlatformService accountnumberformatservice.AccountNumberFormatWritePlatformService,
) *CreateAccountNumberFormatCommandHandler {
	return &CreateAccountNumberFormatCommandHandler{
		accountNumberFormatWritePlatformService: accountNumberFormatWritePlatformService,
	}
}

func (h *CreateAccountNumberFormatCommandHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "ACCOUNTNUMBERFORMAT", Action: "CREATE"}
}

func (h *CreateAccountNumberFormatCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.accountNumberFormatWritePlatformService.CreateAccountNumberFormat(command)
}
