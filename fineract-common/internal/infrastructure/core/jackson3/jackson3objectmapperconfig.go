package jackson3

import "encoding/json"

// Jackson3ObjectMapperConfig configures the application's JSON mapper (Jackson 3
// equivalent).
//
// In Java this defines a Jackson 3 JsonMapper bean configured to agree with the
// Jackson 2 mapper that serves the REST API:
//   - the Jackson3WebFormatModule (custom date/Month/ExternalId formats)
//   - NON_NULL inclusion
//   - FAIL_ON_UNKNOWN_PROPERTIES disabled
//   - case-insensitive enums enabled
//   - WRITE_DATES_AS_TIMESTAMPS and WRITE_DURATIONS_AS_TIMESTAMPS enabled
//     (Jackson 3 turned these off; keeping them matches Jackson 2)
//
// Go has no Jackson — this becomes a configurator for your JSON codec (likely
// encoding/json plus custom MarshalJSON/UnmarshalJSON methods on the types).
// The Go equivalents of the module's custom formats are the MarshalJSON/
// UnmarshalJSON methods on LocalDate/ExternalId/Month wrappers (see
// Jackson3WebFormatModule.go) — encoding/json invokes them automatically.
type Jackson3ObjectMapperConfig struct{}

func NewJackson3ObjectMapperConfig() *Jackson3ObjectMapperConfig {
	return &Jackson3ObjectMapperConfig{}
}

// Jackson3ObjectMapper returns the configured JSON encoder/decoder.
//
// The Jackson feature settings map to encoding/json behavior or library
// configuration:
//   - NON_NULL inclusion → the `omitempty` struct tag on fields (or a custom
//     encoder option in libraries that support it — encoding/json's `omitempty`
//     omits zero values including nil pointers, which is the NON_NULL behavior
//     for pointer fields but also omits zero numbers/strings — flagged)
//   - FAIL_ON_UNKNOWN_PROPERTIES disabled → encoding/json ignores unknown
//     fields by default (the `DisallowUnknownFields` decoder option is the
//     opposite — not used)
//   - ACCEPT_CASE_INSENSITIVE_ENUMS → encoding/json's UnmarshalJSON on the enum
//     types must match names case-insensitively (per the enum conversions, e.g.
//     CaseInsensitiveEnum... for the investor attribute enums)
//   - WRITE_DATES_AS_TIMESTAMPS → the LocalDate/etc. MarshalJSON methods
//     control the format (the Java keeps the Jackson 2 array/string formats —
//     see Jackson3WebFormatModule)
func (c *Jackson3ObjectMapperConfig) Jackson3ObjectMapper() *json.Encoder {
	encoder := json.NewEncoder(nil) // placeholder — wire to your response writer
	encoder.SetEscapeHTML(false)    // common Jackson-compatible setting
	return encoder
}
