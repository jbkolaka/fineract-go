package exception

import (
	"strconv"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// CodeValueNotFoundException is thrown when a code value is not found.
type CodeValueNotFoundException struct {
	*coreexception.AbstractPlatformResourceNotFoundException
}

func NewCodeValueNotFoundExceptionByID(id int64) *CodeValueNotFoundException {
	return &CodeValueNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.codevalue.id.invalid",
			"Code value with identifier "+strconv.FormatInt(id, 10)+" does not exist",
			id,
		),
	}
}

func NewCodeValueNotFoundExceptionByCodeNameAndID(codeName string, id int64) *CodeValueNotFoundException {
	return &CodeValueNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.codevalue.codename.id.combination.invalid",
			"Code value with identifier "+strconv.FormatInt(id, 10)+" does not exist for a code with name "+codeName,
			id, codeName,
		),
	}
}

func NewCodeValueNotFoundExceptionByCodeNameAndLabel(codeName, label string) *CodeValueNotFoundException {
	return &CodeValueNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.codevalue.codename.id.combination.invalid",
			"Code value with label "+label+" does not exist for a code with name "+codeName,
			label, codeName,
		),
	}
}

func NewCodeValueNotFoundExceptionByIDWithError(id int64, cause error) *CodeValueNotFoundException {
	return &CodeValueNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.codevalue.id.invalid",
			"Code value with identifier "+strconv.FormatInt(id, 10)+" does not exist",
			id,
			cause,
		),
	}
}
