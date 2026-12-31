package serialization

// CommandSerializerDefaultToJSON is the default implementation of
// CommandSerializer that serializes commands into JSON.
type CommandSerializerDefaultToJSON struct {
	excludeNothingWithPrettyPrintingOff *ExcludeNothingWithPrettyPrintingOffJSONSerializerGoogleGson
}

func NewCommandSerializerDefaultToJSON(excludeNothingWithPrettyPrintingOff *ExcludeNothingWithPrettyPrintingOffJSONSerializerGoogleGson) *CommandSerializerDefaultToJSON {
	return &CommandSerializerDefaultToJSON{excludeNothingWithPrettyPrintingOff: excludeNothingWithPrettyPrintingOff}
}

func (s *CommandSerializerDefaultToJSON) SerializeCommandToJSON(command interface{}) string {
	return s.excludeNothingWithPrettyPrintingOff.Serialize(command)
}
