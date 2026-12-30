package handler

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/transfer/service"
)

// ProposeClientTransferCommandHandler handles the PROPOSETRANSFER command for CLIENT.
type ProposeClientTransferCommandHandler struct {
	writePlatformService service.TransferWritePlatformService
}

func NewProposeClientTransferCommandHandler(writePlatformService service.TransferWritePlatformService) *ProposeClientTransferCommandHandler {
	return &ProposeClientTransferCommandHandler{
		writePlatformService: writePlatformService,
	}
}

// CommandType returns the command metadata that was declared via @CommandType.
// entity: "CLIENT", action: "PROPOSETRANSFER"
func (h *ProposeClientTransferCommandHandler) CommandType() handler.CommandType {
	return handler.CommandType{
		Entity: "CLIENT",
		Action: "PROPOSETRANSFER",
	}
}

// ProcessCommand processes the PROPOSETRANSFER command.
// In Java this method is annotated with @Transactional; in Go the transaction
// boundary is typically managed by the caller (e.g. a middleware or the service layer),
// so it is not represented here.
func (h *ProposeClientTransferCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.ProposeClientTransfer(command.EntityID(), command)
}
