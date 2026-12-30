package handler

import (
	codeservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	commandshandler "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/handler"
)

// DeleteCodeValueCommandHandler handles the DELETE command for CODEVALUE.
type DeleteCodeValueCommandHandler struct {
	writePlatformService codeservice.CodeValueWritePlatformService
}

func NewDeleteCodeValueCommandHandler(writePlatformService codeservice.CodeValueWritePlatformService) *DeleteCodeValueCommandHandler {
	return &DeleteCodeValueCommandHandler{writePlatformService: writePlatformService}
}

func (h *DeleteCodeValueCommandHandler) CommandType() commandshandler.CommandType {
	return commandshandler.CommandType{Entity: "CODEVALUE", Action: "DELETE"}
}

func (h *DeleteCodeValueCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.DeleteCodeValue(command.EntityID(), command.SubentityID())
}
