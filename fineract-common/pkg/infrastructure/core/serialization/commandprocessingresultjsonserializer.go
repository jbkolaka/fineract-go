package serialization

import "encoding/json"

// CommandProcessingResultJSONSerializer is the serializer for
// CommandProcessingResult.
//
// In Java this uses Gson with the type adapters registered, serializeNulls()
// enabled (null fields are written). Go's encoding/json writes null for nil
// pointers (without omitempty tags) — the Go equivalent is encoding/json with
// the DTOs' JSON tags (no omitempty where the Java's serializeNulls writes null).
type CommandProcessingResultJSONSerializer struct{}

func NewCommandProcessingResultJSONSerializer() *CommandProcessingResultJSONSerializer {
	return &CommandProcessingResultJSONSerializer{}
}

// Serialize serializes the result to JSON, returning "" for a null result.
func (s *CommandProcessingResultJSONSerializer) Serialize(result interface{}) string {
	serializedResult, err := json.Marshal(result)
	if err != nil {
		return ""
	}
	if string(serializedResult) == "null" {
		return ""
	}
	return string(serializedResult)
}
