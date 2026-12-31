package serialization

import "encoding/json"

// ExcludeNothingWithPrettyPrintingOffJSONSerializerGoogleGson is a Gson
// implementation that serializes all fields of any object passed to it.
//
// Go has no Gson — the Go equivalent is encoding/json (which serializes all
// exported fields) with the "no pretty printing" (compact) default.
type ExcludeNothingWithPrettyPrintingOffJSONSerializerGoogleGson struct{}

func NewExcludeNothingWithPrettyPrintingOffJSONSerializerGoogleGson() *ExcludeNothingWithPrettyPrintingOffJSONSerializerGoogleGson {
	return &ExcludeNothingWithPrettyPrintingOffJSONSerializerGoogleGson{}
}

// Serialize serializes the object to JSON, returning "" for a null result
// (matching the Java's "null" handling).
func (s *ExcludeNothingWithPrettyPrintingOffJSONSerializerGoogleGson) Serialize(result interface{}) string {
	serializedResult, err := json.Marshal(result)
	if err != nil {
		return ""
	}
	if string(serializedResult) == "null" {
		return ""
	}
	return string(serializedResult)
}
