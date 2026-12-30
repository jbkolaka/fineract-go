package handler

import (
	configurationservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	commandshandler "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/handler"
)

// UpdateGlobalConfigurationCommandHandler handles the UPDATE command for
// CONFIGURATION.
type UpdateGlobalConfigurationCommandHandler struct {
	writePlatformService configurationservice.GlobalConfigurationWritePlatformService
}

func NewUpdateGlobalConfigurationCommandHandler(
	writePlatformService configurationservice.GlobalConfigurationWritePlatformService,
) *UpdateGlobalConfigurationCommandHandler {
	return &UpdateGlobalConfigurationCommandHandler{writePlatformService: writePlatformService}
}

func (h *UpdateGlobalConfigurationCommandHandler) CommandType() commandshandler.CommandType {
	return commandshandler.CommandType{Entity: "CONFIGURATION", Action: "UPDATE"}
}

func (h *UpdateGlobalConfigurationCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.Update(command.EntityID(), command)
}
