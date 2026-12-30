package exception

import (
	"strconv"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// CodeNotFoundException is thrown when a code is not found.
type CodeNotFoundException struct {
	*coreexception.AbstractPlatformResourceNotFoundException
}

func NewCodeNotFoundExceptionByName(name string) *CodeNotFoundException {
	return &CodeNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.code.not.found",
			"Code with name `"+name+"` does not exist",
			name,
		),
	}
}

func NewCodeNotFoundExceptionByID(codeID int64) *CodeNotFoundException {
	return &CodeNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.code.identifier.not.found",
			"Code with identifier `"+strconv.FormatInt(codeID, 10)+"` does not exist",
			codeID,
		),
	}
}

func NewCodeNotFoundExceptionByNameWithError(name string, cause error) *CodeNotFoundException {
	return &CodeNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.code.not.found",
			"Code with name `"+name+"` does not exist",
			name,
			cause,
		),
	}
}

func NewCodeNotFoundExceptionByIDWithError(codeID int64, cause error) *CodeNotFoundException {
	return &CodeNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.code.identifier.not.found",
			"Code with identifier `"+strconv.FormatInt(codeID, 10)+"` does not exist",
			codeID,
			cause,
		),
	}
}
