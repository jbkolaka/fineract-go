package handler

import (
	"context"
	"encoding/json"
)

const (
	EntityAccountTransfer = "ACCOUNTTRANSFER"
	ActionCreate          = "CREATE"
)

type JSONCommand struct {
	CommandID   *int64          `json:"commandId,omitempty"`
	EntityID    *int64          `json:"entityId,omitempty"`
	Subresource *int64          `json:"subresourceId,omitempty"`
	RawJSON     json.RawMessage `json:"rawJson"`
}

type CommandProcessingResult struct {
	CommandID     *int64         `json:"commandId,omitempty"`
	OfficeID      *int64         `json:"officeId,omitempty"`
	GroupID       *int64         `json:"groupId,omitempty"`
	ClientID      *int64         `json:"clientId,omitempty"`
	LoanID        *int64         `json:"loanId,omitempty"`
	SavingsID     *int64         `json:"savingsId,omitempty"`
	SubResourceID *int64         `json:"subResourceId,omitempty"`
	ResourceID    *int64         `json:"resourceId,omitempty"`
	TransactionID string         `json:"transactionId,omitempty"`
	Changes       map[string]any `json:"changes,omitempty"`
}

// CommandSourceHandler mirrors Fineract's NewCommandSourceHandler interface.
type CommandSourceHandler interface {
	Entity() string
	Action() string
	ProcessCommand(ctx context.Context, command JSONCommand) (CommandProcessingResult, error)
}

type AccountTransfersWriteService interface {
	Create(ctx context.Context, command JSONCommand) (CommandProcessingResult, error)
}

type CreateAccountTransferCommandHandler struct {
	writeService AccountTransfersWriteService
}

func NewCreateAccountTransferCommandHandler(writeService AccountTransfersWriteService) *CreateAccountTransferCommandHandler {
	return &CreateAccountTransferCommandHandler{
		writeService: writeService,
	}
}

func (h *CreateAccountTransferCommandHandler) Entity() string {
	return EntityAccountTransfer
}

func (h *CreateAccountTransferCommandHandler) Action() string {
	return ActionCreate
}

func (h *CreateAccountTransferCommandHandler) ProcessCommand(ctx context.Context, command JSONCommand) (CommandProcessingResult, error) {
	return h.writeService.Create(ctx, command)
}
