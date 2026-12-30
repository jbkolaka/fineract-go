package handler

import (
	codeservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	commandshandler "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/handler"
)

// CreateCodeValueCommandHandler handles the CREATE command for CODEVALUE.
type CreateCodeValueCommandHandler struct {
	writePlatformService codeservice.CodeValueWritePlatformService
}

func NewCreateCodeValueCommandHandler(writePlatformService codeservice.CodeValueWritePlatformService) *CreateCodeValueCommandHandler {
	return &CreateCodeValueCommandHandler{writePlatformService: writePlatformService}
}

func (h *CreateCodeValueCommandHandler) CommandType() commandshandler.CommandType {
	return commandshandler.CommandType{Entity: "CODEVALUE", Action: "CREATE"}
}

func (h *CreateCodeValueCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.CreateCodeValue(command)
}
