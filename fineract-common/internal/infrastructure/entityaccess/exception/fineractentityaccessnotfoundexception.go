package exception

import "fmt"

type AbstractPlatformResourceNotFoundError struct {
	GlobalisationMessageCode string
	DefaultUserMessage       string
	DefaultUserMessageArgs   []any
}

func (e *AbstractPlatformResourceNotFoundError) Error() string {
	return e.DefaultUserMessage
}

type FineractEntityAccessNotFoundError struct {
	AbstractPlatformResourceNotFoundError
}

func NewFineractEntityAccessNotFoundErrorByID(id int64) *FineractEntityAccessNotFoundError {
	return &FineractEntityAccessNotFoundError{
		AbstractPlatformResourceNotFoundError: AbstractPlatformResourceNotFoundError{
			GlobalisationMessageCode: "error.msg.entityaccess.id.invalid",
			DefaultUserMessage:       fmt.Sprintf("FineractEntityAccess with identifier %d does not exist", id),
			DefaultUserMessageArgs:   []any{id},
		},
	}
}

func NewFineractEntityAccessNotFoundErrorByCodeName(codeName string) *FineractEntityAccessNotFoundError {
	return &FineractEntityAccessNotFoundError{
		AbstractPlatformResourceNotFoundError: AbstractPlatformResourceNotFoundError{
			GlobalisationMessageCode: "error.msg.entityaccess.id.invalid",
			DefaultUserMessage:       fmt.Sprintf("FineractEntityAccess with identifier %s does not exist", codeName),
		},
	}
}
