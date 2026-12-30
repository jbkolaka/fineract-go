package handler

import (
	"context"
)

const ActionUndo = "UNDO"

type AccountTransfersUndoService interface {
	Undo(ctx context.Context, command JSONCommand) (CommandProcessingResult, error)
}

type UndoAccountTransferCommandHandler struct {
	writeService AccountTransfersUndoService
}

func NewUndoAccountTransferCommandHandler(writeService AccountTransfersUndoService) *UndoAccountTransferCommandHandler {
	return &UndoAccountTransferCommandHandler{
		writeService: writeService,
	}
}

func (h *UndoAccountTransferCommandHandler) Entity() string {
	return EntityAccountTransfer
}

func (h *UndoAccountTransferCommandHandler) Action() string {
	return ActionUndo
}

func (h *UndoAccountTransferCommandHandler) ProcessCommand(ctx context.Context, command JSONCommand) (CommandProcessingResult, error) {
	return h.writeService.Undo(ctx, command)
}
