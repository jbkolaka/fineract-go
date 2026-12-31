package coreexception

import (
	commanddomain "github.com/jbkolaka/fineract-go/fineract-common/internal/commands/service"
)

// IdempotentCommandProcessSucceedException is thrown when a command is sent with
// the same action, entity and idempotency key and the previous processing
// succeeded.
type IdempotentCommandProcessSucceedException struct {
	*AbstractIdempotentCommandException
	statusCode *int
}

func NewIdempotentCommandProcessSucceedException(wrapper *commanddomain.CommandWrapper, idempotencyKey string, command *commanddomain.CommandSource) *IdempotentCommandProcessSucceedException {
	return &IdempotentCommandProcessSucceedException{
		AbstractIdempotentCommandException: newAbstractIdempotentCommandException(
			wrapper.ActionName, wrapper.EntityName, idempotencyKey, command.Result()),
		statusCode: command.ResultStatusCode(),
	}
}

func (e *IdempotentCommandProcessSucceedException) GetStatusCode() *int {
	return e.statusCode
}
