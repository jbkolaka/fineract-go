package handler

import (
	configurationservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	commandshandler "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/handler"
)

// UpdateExternalServiceConfigurationCommandHandler handles the UPDATE command
// for EXTERNALSERVICES.
type UpdateExternalServiceConfigurationCommandHandler struct {
	writePlatformService configurationservice.ExternalServiceWritePlatformService
}

func NewUpdateExternalServiceConfigurationCommandHandler(
	writePlatformService configurationservice.ExternalServiceWritePlatformService,
) *UpdateExternalServiceConfigurationCommandHandler {
	return &UpdateExternalServiceConfigurationCommandHandler{writePlatformService: writePlatformService}
}

func (h *UpdateExternalServiceConfigurationCommandHandler) CommandType() commandshandler.CommandType {
	return commandshandler.CommandType{Entity: "EXTERNALSERVICES", Action: "UPDATE"}
}

func (h *UpdateExternalServiceConfigurationCommandHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.writePlatformService.UpdateExternalServicesProperties("", command)
}
