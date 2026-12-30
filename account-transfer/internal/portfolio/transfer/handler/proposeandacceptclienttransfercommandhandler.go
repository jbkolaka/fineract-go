package handler

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/transfer/service"
)

// AcceptClientTransferCommandHandler handles the ACCEPTTRANSFER command for CLIENT.
type AcceptClientTransferCommandHandler struct {
	writePlatformService service.TransferWritePlatformService
}

func NewAcceptClientTransferCommandHandler(writePlatformService service.TransferWritePlatformService) *AcceptClientTransferCommandHandler {
	return &AcceptClientTransferCommandHandler{
		writePlatformService: writePlatformService,
	}
}

// CommandType returns the command metadata that was declared via @CommandType.
// entity: "CLIENT", action: "ACCEPTTRANSFER"
func (h *AcceptClientTransferCommandHandler) CommandType() handler.CommandType {
	return handler.CommandType{
		Entity: "CLIENT",
		Action: "ACCEPTTRANSFER",
	}
}

// ProcessCommand processes the ACCEPTTRANSFER command.
// In Java this method is annotated with @Transactional; in Go the transaction
// boundary is typically managed by the caller (e.g. a middleware or the service layer),
// so it is not represented here.
func (h *AcceptClientTransferCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.AcceptClientTransfer(command.EntityID(), command)
}
