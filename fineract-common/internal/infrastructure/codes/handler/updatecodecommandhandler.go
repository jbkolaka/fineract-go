package handler

import (
	codeservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	commandshandler "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/handler"
)

// UpdateCodeCommandHandler handles the UPDATE command for CODE.
type UpdateCodeCommandHandler struct {
	writePlatformService codeservice.CodeWritePlatformService
}

func NewUpdateCodeCommandHandler(writePlatformService codeservice.CodeWritePlatformService) *UpdateCodeCommandHandler {
	return &UpdateCodeCommandHandler{writePlatformService: writePlatformService}
}

func (h *UpdateCodeCommandHandler) CommandType() commandshandler.CommandType {
	return commandshandler.CommandType{Entity: "CODE", Action: "UPDATE"}
}

func (h *UpdateCodeCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.UpdateCode(command.EntityID(), command)
}
