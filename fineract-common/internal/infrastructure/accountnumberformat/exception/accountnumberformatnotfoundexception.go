package accountnumberformatexception

import (
	"strconv"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// AccountNumberFormatNotFoundException is thrown when an account number format
// with the given id does not exist.
type AccountNumberFormatNotFoundException struct {
	*coreexception.AbstractPlatformResourceNotFoundException
}

func NewAccountNumberFormatNotFoundException(id int64) *AccountNumberFormatNotFoundException {
	return &AccountNumberFormatNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.account.number.format.id.invalid",
			"AccountNumber format with identifier "+strconv.FormatInt(id, 10)+" does not exist",
			id,
		),
	}
}

func NewAccountNumberFormatNotFoundExceptionWithError(id int64, cause error) *AccountNumberFormatNotFoundException {
	return &AccountNumberFormatNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.account.number.format.id.invalid",
			"AccountNumber format with identifier "+strconv.FormatInt(id, 10)+" does not exist",
			id,
			cause,
		),
	}
}
