package migration

type SchemaUpgradeNeededError struct {
	Message string
}

func NewSchemaUpgradeNeededError(message string) *SchemaUpgradeNeededError {
	return &SchemaUpgradeNeededError{Message: message}
}

func (e *SchemaUpgradeNeededError) Error() string {
	return e.Message
}
