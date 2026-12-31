package serialization

// CommandSerializer serializes commands into another format.
type CommandSerializer interface {
	SerializeCommandToJSON(command interface{}) string
}
