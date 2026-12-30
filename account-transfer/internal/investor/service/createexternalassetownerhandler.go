package service

import (
	"github.com/jbkolaka/fineract-go/batch-cob/internal/commands/handler"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// CreateExternalAssetOwnerHandler handles the CREATE command for EXTERNAL_ASSET_OWNER.
type CreateExternalAssetOwnerHandler struct {
	externalAssetOwnersWriteService ExternalAssetOwnersWriteService
}

func NewCreateExternalAssetOwnerHandler(externalAssetOwnersWriteService ExternalAssetOwnersWriteService) *CreateExternalAssetOwnerHandler {
	return &CreateExternalAssetOwnerHandler{
		externalAssetOwnersWriteService: externalAssetOwnersWriteService,
	}
}

func (h *CreateExternalAssetOwnerHandler) CommandType() handler.CommandType {
	return handler.CommandType{Entity: "EXTERNAL_ASSET_OWNER", Action: "CREATE"}
}

func (h *CreateExternalAssetOwnerHandler) ProcessCommand(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	return h.externalAssetOwnersWriteService.CreateExternalAssetOwner(command)
}
