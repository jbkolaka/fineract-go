package handler

import "context"

type DeleteEntityToEntityMappingCommandHandler struct {
	fineractEntityAccessWriteService FineractEntityAccessWriteService
}

func NewDeleteEntityToEntityMappingCommandHandler(
	fineractEntityAccessWriteService FineractEntityAccessWriteService,
) *DeleteEntityToEntityMappingCommandHandler {
	return &DeleteEntityToEntityMappingCommandHandler{
		fineractEntityAccessWriteService: fineractEntityAccessWriteService,
	}
}

func (h *DeleteEntityToEntityMappingCommandHandler) Entity() string {
	return "ENTITYMAPPING"
}

func (h *DeleteEntityToEntityMappingCommandHandler) Action() string {
	return "DELETE"
}

func (h *DeleteEntityToEntityMappingCommandHandler) ProcessCommand(ctx context.Context, command JsonCommand) (CommandProcessingResult, error) {
	return h.fineractEntityAccessWriteService.DeleteEntityToEntityMapping(ctx, command.EntityID())
}
