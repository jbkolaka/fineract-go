package handler

import (
	"context"
)

const ActionRefundByTransfer = "REFUNDBYTRANSFER"

type AccountTransfersRefundService interface {
	RefundByTransfer(ctx context.Context, command JSONCommand) (CommandProcessingResult, error)
}

type RefundByTransferCommandHandler struct {
	writeService AccountTransfersRefundService
}

func NewRefundByTransferCommandHandler(writeService AccountTransfersRefundService) *RefundByTransferCommandHandler {
	return &RefundByTransferCommandHandler{
		writeService: writeService,
	}
}

func (h *RefundByTransferCommandHandler) Entity() string {
	return EntityAccountTransfer
}

func (h *RefundByTransferCommandHandler) Action() string {
	return ActionRefundByTransfer
}

func (h *RefundByTransferCommandHandler) ProcessCommand(ctx context.Context, command JSONCommand) (CommandProcessingResult, error) {
	return h.writeService.RefundByTransfer(ctx, command)
}
