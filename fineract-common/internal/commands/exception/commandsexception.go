package exception

// RollbackTransactionNotApprovedException is thrown when a maker-checker
// rollback of a transaction was not approved.
type RollbackTransactionNotApprovedException struct {
	result any
	message string
}

func NewRollbackTransactionNotApprovedException(result any, message string) *RollbackTransactionNotApprovedException {
	return &RollbackTransactionNotApprovedException{result: result, message: message}
}

func (e *RollbackTransactionNotApprovedException) Result() any {
	return e.result
}

func (e *RollbackTransactionNotApprovedException) Error() string {
	if e.message != "" {
		return e.message
	}
	return "Rollback transaction is not approved"
}

// UnsupportedCommandException is thrown when a command is not supported.
type UnsupportedCommandException struct {
	commandName string
	message     string
}

func NewUnsupportedCommandException(commandName, message string) *UnsupportedCommandException {
	return &UnsupportedCommandException{commandName: commandName, message: message}
}

func (e *UnsupportedCommandException) UnsupportedCommandName() string {
	return e.commandName
}

func (e *UnsupportedCommandException) Error() string {
	return e.message
}
