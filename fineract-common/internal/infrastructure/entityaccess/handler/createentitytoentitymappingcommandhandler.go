package handler

import "context"

type JsonCommand interface {
	EntityID() int64
	Json() string
}

type CommandProcessingResult struct{}

type FineractEntityAccessWriteService interface {
	CreateEntityToEntityMapping(ctx context.Context, relID int64, command JsonCommand) (CommandProcessingResult, error)
	UpdateEntityToEntityMapping(ctx context.Context, mapID int64, command JsonCommand) (CommandProcessingResult, error)
	DeleteEntityToEntityMapping(ctx context.Context, mapID int64) (CommandProcessingResult, error)
}

type NewCommandSourceHandler interface {
	Entity() string
	Action() string
	ProcessCommand(ctx context.Context, command JsonCommand) (CommandProcessingResult, error)
}

type CreateEntityToEntityMappingCommandHandler struct {
	fineractEntityAccessWriteService FineractEntityAccessWriteService
}

func NewCreateEntityToEntityMappingCommandHandler(
	fineractEntityAccessWriteService FineractEntityAccessWriteService,
) *CreateEntityToEntityMappingCommandHandler {
	return &CreateEntityToEntityMappingCommandHandler{
		fineractEntityAccessWriteService: fineractEntityAccessWriteService,
	}
}

func (h *CreateEntityToEntityMappingCommandHandler) Entity() string {
	return "ENTITYMAPPING"
}

func (h *CreateEntityToEntityMappingCommandHandler) Action() string {
	return "CREATE"
}

func (h *CreateEntityToEntityMappingCommandHandler) ProcessCommand(ctx context.Context, command JsonCommand) (CommandProcessingResult, error) {
	return h.fineractEntityAccessWriteService.CreateEntityToEntityMapping(ctx, command.EntityID(), command)
}
