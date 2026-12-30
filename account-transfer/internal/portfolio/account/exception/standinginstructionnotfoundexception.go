package exception

import (
	"fmt"
)

type ResourceNotFoundError struct {
	Code    string `json:"userMessageGlobalisationCode"`
	Message string `json:"defaultUserMessage"`
	Args    []any  `json:"args,omitempty"`
}

func (e *ResourceNotFoundError) Error() string {
	return e.Message
}

type StandingInstructionNotFoundError struct {
	ResourceNotFoundError
	ID int64 `json:"-"`
}

func NewStandingInstructionNotFoundError(id int64) *StandingInstructionNotFoundError {
	return &StandingInstructionNotFoundError{
		ResourceNotFoundError: ResourceNotFoundError{
			Code:    "error.msg.standinginstruction.id.invalid",
			Message: fmt.Sprintf("AccountTransferStandingInstruction with identifier %d does not exist", id),
			Args:    []any{id},
		},
		ID: id,
	}
}
