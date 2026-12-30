package handler

import (
	codeservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	commandshandler "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/handler"
)

// UpdateCodeValueCommandHandler handles the UPDATE command for CODEVALUE.
type UpdateCodeValueCommandHandler struct {
	writePlatformService codeservice.CodeValueWritePlatformService
}

func NewUpdateCodeValueCommandHandler(writePlatformService codeservice.CodeValueWritePlatformService) *UpdateCodeValueCommandHandler {
	return &UpdateCodeValueCommandHandler{writePlatformService: writePlatformService}
}

func (h *UpdateCodeValueCommandHandler) CommandType() commandshandler.CommandType {
	return commandshandler.CommandType{Entity: "CODEVALUE", Action: "UPDATE"}
}

func (h *UpdateCodeValueCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.UpdateCodeValue(command.SubentityID(), command)
}
