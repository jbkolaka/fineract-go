package handler

// CommandType identifies a command by entity and action (the Go equivalent of
// the @CommandType annotation).
type CommandType struct {
	Entity string
	Action string
}
