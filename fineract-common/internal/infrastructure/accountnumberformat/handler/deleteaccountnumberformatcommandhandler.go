package handler

import (
	accountnumberformatservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/handler"
)

// DeleteAccountNumberFormatCommandHandler handles the DELETE command for
// ACCOUNTNUMBERFORMAT.
type DeleteAccountNumberFormatCommandHandler struct {
	accountNumberFormatWritePlatformService accountnumberformatservice.AccountNumberFormatWritePlatformService
}

func NewDeleteAccountNumberFormatCommandHandler(
	accountNumberFormatWritePlatformService accountnumberformatservice.AccountNumberFormatWritePlatformService,
) *DeleteAccountNumberFormatCommandHandler {
	return &DeleteAccountNumberFormatCommandHandler{
		accountNumberFormatWritePlatformService: accountNumberFormatWritePlatformService,
	}
}

func (h *DeleteAccountNumberFormatCommandHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "ACCOUNTNUMBERFORMAT", Action: "DELETE"}
}

func (h *DeleteAccountNumberFormatCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.accountNumberFormatWritePlatformService.DeleteAccountNumberFormat(command.EntityID())
}
