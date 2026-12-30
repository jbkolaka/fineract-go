package handler

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/transfer/service"
)

// WithdrawClientTransferCommandHandler handles the WITHDRAWTRANSFER command for CLIENT.
type WithdrawClientTransferCommandHandler struct {
	writePlatformService service.TransferWritePlatformService
}

func NewWithdrawClientTransferCommandHandler(writePlatformService service.TransferWritePlatformService) *WithdrawClientTransferCommandHandler {
	return &WithdrawClientTransferCommandHandler{
		writePlatformService: writePlatformService,
	}
}

// CommandType returns the command metadata that was declared via @CommandType.
// entity: "CLIENT", action: "WITHDRAWTRANSFER"
func (h *WithdrawClientTransferCommandHandler) CommandType() handler.CommandType {
	return handler.CommandType{
		Entity: "CLIENT",
		Action: "WITHDRAWTRANSFER",
	}
}

// ProcessCommand processes the WITHDRAWTRANSFER command.
// In Java this method is annotated with @Transactional; in Go the transaction
// boundary is typically managed by the caller (e.g. a middleware or the service layer),
// so it is not represented here.
func (h *WithdrawClientTransferCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.WithdrawClientTransfer(command.EntityID(), command)
}
