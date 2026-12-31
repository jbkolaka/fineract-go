package coreexception

const IdempotentCacheHeader = "x-served-from-cache"

// AbstractIdempotentCommandException is the base for idempotent command
// exceptions.
type AbstractIdempotentCommandException struct {
	*AbstractPlatformException
	Action         string
	Entity         string
	IdempotencyKey string
	Response       string
}

func newAbstractIdempotentCommandException(action, entity, idempotencyKey, response string) *AbstractIdempotentCommandException {
	return &AbstractIdempotentCommandException{
		AbstractPlatformException: NewAbstractPlatformException("", ""),
		Action:                    action,
		Entity:                    entity,
		IdempotencyKey:            idempotencyKey,
		Response:                  response,
	}
}

func (e *AbstractIdempotentCommandException) AsIdempotentCommandProcessSucceedException() (*IdempotentCommandProcessSucceedException, bool) {
	return nil, false
}

func (e *AbstractIdempotentCommandException) AsIdempotentCommandProcessUnderProcessingException() (*IdempotentCommandProcessUnderProcessingException, bool) {
	return nil, false
}

func (e *AbstractIdempotentCommandException) AsIdempotentCommandProcessFailedException() (*IdempotentCommandProcessFailedException, bool) {
	return nil, false
}
