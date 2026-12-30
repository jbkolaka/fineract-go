package exception

import "fmt"

type AccountTransferNotFoundException struct {
	ResourceNotFoundError
	ID int64 `json:"-"`
}

func NewAccountTransferNotFoundException(id int64) *AccountTransferNotFoundException {
	return &AccountTransferNotFoundException{
		ResourceNotFoundError: ResourceNotFoundError{
			Code:    "error.msg.accounttransfer.id.invalid",
			Message: fmt.Sprintf("Account transfer with identifier %d does not exist", id),
			Args:    []any{id},
		},
		ID: id,
	}
}
