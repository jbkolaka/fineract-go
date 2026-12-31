package coreexception

import (
	commanddomain "github.com/jbkolaka/fineract-go/fineract-common/internal/commands/service"
)

// IdempotentCommandProcessUnderProcessingException is thrown when a command is
// sent with the same action, entity and idempotency key and the previous
// processing is still under processing.
type IdempotentCommandProcessUnderProcessingException struct {
	*AbstractIdempotentCommandException
}

func NewIdempotentCommandProcessUnderProcessingException(wrapper *commanddomain.CommandWrapper, idempotencyKey string) *IdempotentCommandProcessUnderProcessingException {
	return &IdempotentCommandProcessUnderProcessingException{
		AbstractIdempotentCommandException: newAbstractIdempotentCommandException(
			wrapper.ActionName, wrapper.EntityName, idempotencyKey, wrapper.JSON),
	}
}

func NewIdempotentCommandProcessUnderProcessingExceptionWithError(wrapper *commanddomain.CommandWrapper, idempotencyKey string, e error) *IdempotentCommandProcessUnderProcessingException {
	return &IdempotentCommandProcessUnderProcessingException{
		AbstractIdempotentCommandException: newAbstractIdempotentCommandException(
			wrapper.ActionName, wrapper.EntityName, idempotencyKey, wrapper.JSON),
	}
}
