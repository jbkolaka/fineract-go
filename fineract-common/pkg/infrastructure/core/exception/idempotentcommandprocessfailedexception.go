package coreexception

import (
	commanddomain "github.com/jbkolaka/fineract-go/fineract-common/internal/commands/service"
)

// IdempotentCommandProcessFailedException is thrown when a command is sent with
// the same action, entity and idempotency key and the previous processing failed.
type IdempotentCommandProcessFailedException struct {
	*AbstractIdempotentCommandException
	statusCode *int
}

func NewIdempotentCommandProcessFailedException(wrapper *commanddomain.CommandWrapper, idempotencyKey string, command *commanddomain.CommandSource) *IdempotentCommandProcessFailedException {
	return &IdempotentCommandProcessFailedException{
		AbstractIdempotentCommandException: newAbstractIdempotentCommandException(
			wrapper.ActionName, wrapper.ActionName, idempotencyKey, command.Result()),
		statusCode: command.ResultStatusCode(),
	}
}

func (e *IdempotentCommandProcessFailedException) GetStatusCode() int {
	// If the database inconsistent we return http 500 instead of null pointer exception
	if e.statusCode == nil {
		return 500
	}
	return *e.statusCode
}
