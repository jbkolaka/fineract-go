package gson

// JSONExcludeAnnotationBasedExclusionStrategy is the Gson exclusion strategy
// that excludes fields annotated with @JsonExclude from serialization and
// deserialization.
//
// In Java this implements Gson's ExclusionStrategy (shouldSkipField with the
// FieldAttributes reflection, checking the @JsonExclude annotation). Go has no
// Gson ExclusionStrategy — the Go equivalent is:
//   - the `json:"-"` struct tag (the encoding/json built-in field exclusion), or
//   - a custom MarshalJSON/UnmarshalJSON on the containing struct that skips the
//     field, or
//   - a JSON library's exclusion hook.
//
// The Go struct below is the structural counterpart — ShouldSkipField is the
// check, which in Go would read the field's struct tag (the `json:"-"` or a
// custom tag).
type JSONExcludeAnnotationBasedExclusionStrategy struct{}

func NewJSONExcludeAnnotationBasedExclusionStrategy() *JSONExcludeAnnotationBasedExclusionStrategy {
	return &JSONExcludeAnnotationBasedExclusionStrategy{}
}

// ShouldSkipField reports whether the field should be skipped — in Go, the
// field's JSON tag is the equivalent of the @JsonExclude annotation
// (`json:"-"` excludes the field).
func (s *JSONExcludeAnnotationBasedExclusionStrategy) ShouldSkipField(fieldJSONTag string) bool {
	// The Java: fieldAttributes.getAnnotation(JsonExclude.class) != null
	// The Go: the field's `json:"-"` tag (or a custom tag convention)
	return fieldJSONTag == "-"
}

// ShouldSkipClass returns false (matching the Java — the strategy only skips
// fields, not classes).
func (s *JSONExcludeAnnotationBasedExclusionStrategy) ShouldSkipClass(className string) bool {
	return false
}
