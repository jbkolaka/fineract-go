package jackson3

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	coredomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	coreservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// Jackson3WebFormatModule teaches the JSON codec to read and write exactly what
// the Jackson 2 mapper behind Jersey does.
//
// In Java this is a Jackson SimpleModule registering custom ValueSerializer and
// ValueDeserializer implementations for the types below, plus a
// ValueSerializerModifier for LocalDate (string vs array shape) and masked
// values. Go has no Jackson module system — the Go equivalents are the
// MarshalJSON/UnmarshalJSON methods on the types (encoding/json invokes them
// automatically) and custom marshaling on the containing structs for the
// per-field formats.
//
// The formats mirror the JerseyJacksonConverterConfig converters:
//   - LocalDateTime / LocalTime / OffsetDateTime / OffsetTime: ISO formatters
//   - Date: ISO_INSTANT
//   - ExternalId: the value string (or null for empty)
//   - Month: the enum name ("OCTOBER"), or a zero-based ordinal on read
//   - LocalDate: a string (ISO_LOCAL_DATE) for a property, or [year, month, day]
//     array for collections and for types annotated with JsonLocalDateArrayFormat
//   - Masked values: values annotated with @JsonSerialize(using = MaskedValueSerializer.class)
//     are masked via StringUtil.maskValue
type Jackson3WebFormatModule struct{}

func NewJackson3WebFormatModule() *Jackson3WebFormatModule {
	return &Jackson3WebFormatModule{}
}

// LocalDateTime formats: ISO_LOCAL_DATE_TIME (e.g. "2023-05-23T10:15:30").
// In Go, time.Time marshals as RFC3339 by default — to match the Java
// ISO_LOCAL_DATE_TIME, a custom LocalDateTime wrapper type (or a custom
// MarshalJSON on the field) is needed. The Go snippet below shows the format
// functions the wrapper types would call.
func formatLocalDateTime(t time.Time) string {
	return t.Format("2006-01-02T15:04:05")
}

// LocalTime formats: ISO_LOCAL_TIME (e.g. "10:15:30").
func formatLocalTime(t time.Time) string {
	return t.Format("15:04:05")
}

// OffsetDateTime formats: ISO_OFFSET_DATE_TIME (e.g. "2023-05-23T10:15:30+02:00").
func formatOffsetDateTime(t time.Time) string {
	return t.Format(time.RFC3339)
}

// OffsetTime formats: ISO_OFFSET_TIME (e.g. "10:15:30+02:00").
func formatOffsetTime(t time.Time) string {
	return t.Format("15:04:05Z07:00")
}

// Date (java.util.Date) formats: ISO_INSTANT (e.g. "2023-05-23T08:15:30Z").
func formatDate(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

// ExternalId serialization: the value string, or JSON null for an empty
// ExternalId. The Go ExternalID type's MarshalJSON should do this:
func marshalExternalID(externalID *coredomain.ExternalId) ([]byte, error) {
	if externalID == nil || externalID.IsEmpty() {
		return []byte("null"), nil
	}
	return json.Marshal(externalID.Value())
}

// ExternalId deserialization: a JSON string → new ExternalId; anything else →
// the empty ExternalId. The Go ExternalID's UnmarshalJSON should do this:
func unmarshalExternalID(data []byte) (*coredomain.ExternalId, error) {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		// Non-string JSON → the empty ExternalId (matching the Java's
		// `hasToken(VALUE_STRING) ? new ExternalId(getString()) : ExternalId.empty()`)
		return coredomain.EmptyExternalID(), nil
	}
	return coredomain.NewExternalID(s), nil
}

// Month serialization: the enum name ("OCTOBER"), matching Jackson 2 (Jackson 3
// added a numeric format that would break clients). The Go Month type's
// MarshalJSON writes the name; UnmarshalJSON reads the name (case-insensitive)
// or a zero-based ordinal (Jackson 2's enum-ordinal behavior).
func marshalMonth(month time.Month) ([]byte, error) {
	return json.Marshal(strings.ToUpper(month.String()))
}

func unmarshalMonth(data []byte) (time.Month, error) {
	// Try string first (case-insensitive name match)
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		for m := time.January; m <= time.December; m++ {
			if strings.EqualFold(m.String(), s) {
				return m, nil
			}
		}
		return 0, fmt.Errorf("not one of the values accepted for Enum class: %s", s)
	}
	// Try zero-based ordinal (Jackson 2's enum-ordinal behavior)
	var ordinal int
	if err := json.Unmarshal(data, &ordinal); err == nil {
		if ordinal < 0 || ordinal >= 12 {
			return 0, fmt.Errorf("not one of the values accepted for Enum class: ordinal must be between 0 and 11")
		}
		return time.Month(ordinal + 1), nil // time.Month is 1-based (January = 1), Java's Month ordinal is 0-based
	}
	return 0, fmt.Errorf("invalid month value")
}

// LocalDate serialization: a string (ISO_LOCAL_DATE) for a property, or
// [year, month, day] array for collections and types annotated with
// @JsonLocalDateArrayFormat. In Go, the LocalDate wrapper type's MarshalJSON
// would need to know the context (property vs collection vs annotated type) —
// encoding/json can't vary the format by context, so the Java's per-field
// ValueSerializerModifier has no direct Go equivalent. Options:
//   - a LocalDate wrapper type whose MarshalJSON always uses the string format,
//     plus a separate LocalDateArray type for the array-format contexts, or
//   - custom MarshalJSON on the containing structs for the array-format fields.
func formatLocalDate(date time.Time) string {
	return date.Format("2006-01-02")
}

func formatLocalDateArray(date time.Time) []int {
	return []int{date.Year(), int(date.Month()), date.Day()}
}

// Masked values: the Java's @JsonSerialize(using = MaskedValueSerializer.class)
// annotation is a Jackson 2 annotation invisible to Jackson 3 — the Java module
// re-applies the masking via the ValueSerializerModifier so a command's
// credentials aren't written to the command table in the clear. Go has no
// annotation-based per-field serializer — the masking would be:
//   - a custom type (e.g. MaskedString) whose MarshalJSON calls StringUtil.maskValue,
//   - or a custom MarshalJSON on the containing struct that masks the specific fields.
//
// The Java's isMasked check reads the field's @JsonSerialize annotation — the Go
// equivalent is a struct tag or a field type that implies masking.
func maskedValue(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return value
	}
	masked := coreservice.MaskValue(*value)
	return &masked
}
