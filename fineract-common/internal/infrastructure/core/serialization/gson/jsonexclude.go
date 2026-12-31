package gson

// JSONExclude marks a field to be excluded from JSON serialization when using
// the JsonExcludeAnnotationBasedExclusionStrategy.
//
// In Java this is a @Retention(RUNTIME) @Target(FIELD) annotation read by the
// Gson exclusion strategy. Go has no annotation types — the equivalent is a
// struct tag (e.g. `json:"-"` — the standard encoding/json exclusion, or a custom
// tag like `json:"field,exclude"` read by a custom marshaler). Since Go's
// encoding/json already supports `json:"-"` to exclude a field, that's the
// closest built-in equivalent; the JsonExclude annotation's runtime exclusion
// strategy is the Gson-specific mechanism for the same thing.
type JSONExclude struct{}
