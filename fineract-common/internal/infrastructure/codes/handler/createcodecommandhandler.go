package handler

import (
	codeservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	commandshandler "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/handler"
)

// CreateCodeCommandHandler handles the CREATE command for CODE.
type CreateCodeCommandHandler struct {
	writePlatformService codeservice.CodeWritePlatformService
}

func NewCreateCodeCommandHandler(writePlatformService codeservice.CodeWritePlatformService) *CreateCodeCommandHandler {
	return &CreateCodeCommandHandler{writePlatformService: writePlatformService}
}

func (h *CreateCodeCommandHandler) CommandType() commandshandler.CommandType {
	return commandshandler.CommandType{Entity: "CODE", Action: "CREATE"}
}

func (h *CreateCodeCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.CreateCode(command)
}
