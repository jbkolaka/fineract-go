package handler

import (
	accountnumberformatservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/handler"
)

// UpdateAccountNumberFormatCommandHandler handles the UPDATE command for
// ACCOUNTNUMBERFORMAT.
type UpdateAccountNumberFormatCommandHandler struct {
	accountNumberFormatWritePlatformService accountnumberformatservice.AccountNumberFormatWritePlatformService
}

func NewUpdateAccountNumberFormatCommandHandler(
	accountNumberFormatWritePlatformService accountnumberformatservice.AccountNumberFormatWritePlatformService,
) *UpdateAccountNumberFormatCommandHandler {
	return &UpdateAccountNumberFormatCommandHandler{
		accountNumberFormatWritePlatformService: accountNumberFormatWritePlatformService,
	}
}

func (h *UpdateAccountNumberFormatCommandHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "ACCOUNTNUMBERFORMAT", Action: "UPDATE"}
}

func (h *UpdateAccountNumberFormatCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.accountNumberFormatWritePlatformService.UpdateAccountNumberFormat(command.EntityID(), command)
}
