package handler

import (
	codeservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	commandshandler "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/handler"
)

// DeleteCodeCommandHandler handles the DELETE command for CODE.
type DeleteCodeCommandHandler struct {
	writePlatformService codeservice.CodeWritePlatformService
}

func NewDeleteCodeCommandHandler(writePlatformService codeservice.CodeWritePlatformService) *DeleteCodeCommandHandler {
	return &DeleteCodeCommandHandler{writePlatformService: writePlatformService}
}

func (h *DeleteCodeCommandHandler) CommandType() commandshandler.CommandType {
	return commandshandler.CommandType{Entity: "CODE", Action: "DELETE"}
}

func (h *DeleteCodeCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.DeleteCode(command.EntityID())
}
