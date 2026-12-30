package handler

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/transfer/service"
)

// RejectClientTransferCommandHandler handles the REJECTTRANSFER command for CLIENT.
type RejectClientTransferCommandHandler struct {
	writePlatformService service.TransferWritePlatformService
}

func NewRejectClientTransferCommandHandler(writePlatformService service.TransferWritePlatformService) *RejectClientTransferCommandHandler {
	return &RejectClientTransferCommandHandler{
		writePlatformService: writePlatformService,
	}
}

// CommandType returns the command metadata that was declared via @CommandType.
// entity: "CLIENT", action: "REJECTTRANSFER"
func (h *RejectClientTransferCommandHandler) CommandType() handler.CommandType {
	return handler.CommandType{
		Entity: "CLIENT",
		Action: "REJECTTRANSFER",
	}
}

// ProcessCommand processes the REJECTTRANSFER command.
// In Java this method is annotated with @Transactional; in Go the transaction
// boundary is typically managed by the caller (e.g. a middleware or the service layer),
// so it is not represented here.
func (h *RejectClientTransferCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.RejectClientTransfer(command.EntityID(), command)
}
