package handler

import "context"

type UpdateEntityToEntityMappingCommandHandler struct {
	fineractEntityAccessWriteService FineractEntityAccessWriteService
}

func NewUpdateEntityToEntityMappingCommandHandler(
	fineractEntityAccessWriteService FineractEntityAccessWriteService,
) *UpdateEntityToEntityMappingCommandHandler {
	return &UpdateEntityToEntityMappingCommandHandler{
		fineractEntityAccessWriteService: fineractEntityAccessWriteService,
	}
}

func (h *UpdateEntityToEntityMappingCommandHandler) Entity() string {
	return "ENTITYMAPPING"
}

func (h *UpdateEntityToEntityMappingCommandHandler) Action() string {
	return "UPDATE"
}

func (h *UpdateEntityToEntityMappingCommandHandler) ProcessCommand(ctx context.Context, command JsonCommand) (CommandProcessingResult, error) {
	return h.fineractEntityAccessWriteService.UpdateEntityToEntityMapping(ctx, command.EntityID(), command)
}
