package service

import "context"

type FineractEntityAccessWriteService interface {
	CreateEntityToEntityMapping(ctx context.Context, relID int64, command JsonCommand) (CommandProcessingResult, error)
	UpdateEntityToEntityMapping(ctx context.Context, mapID int64, command JsonCommand) (CommandProcessingResult, error)
	DeleteEntityToEntityMapping(ctx context.Context, mapID int64) (CommandProcessingResult, error)
}
