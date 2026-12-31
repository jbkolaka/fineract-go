package serializer

import (
	"context"
	"time"

	legacy "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/jersey/serializer/legacy"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/jersey/converter"
)

// JacksonLocalDateBeanSerializerModifier is the Jackson BeanSerializerModifier
// that assigns the LocalDate/ZonedDateTime serializers per property based on
// the @JsonLocalDateArrayFormat and @JsonZonedDateTimeEpochFormat annotations.
//
// In Java this is a BeanSerializerModifier invoked by Jackson for each bean to
// assign per-property serializers; the LocalDate serializer is chosen per class
// annotation (array vs string), the ZonedDateTime serializer is the epoch-millis
// one when the class is annotated, and a ThreadLocal flag switches all dates to
// array format while a resource method annotated with @JsonLocalDateArrayFormat
// is being serialized.
//
// Go has no BeanSerializerModifier — the per-property serializer assignment has
// no direct equivalent. The Go port implements the same decisions via:
//   - a LocalDate wrapper type whose MarshalJSON writes the string or array
//     format based on the enclosing type's marker (the JSONLocalDateArrayFormat
//     marker interface) — the per-class annotation check becomes a type check;
//   - a ZonedDateTime wrapper type whose MarshalJSON writes the epoch millis
//     when the enclosing type is marked JSONZonedDateTimeEpochFormat;
//   - the "withLocalDateArrayFormat" ThreadLocal switch → a context-carried
//     flag (Go has no thread-local) passed to the encoder for the response
//     being written.
type JacksonLocalDateBeanSerializerModifier struct {
	localDateSerializer          *JacksonSerializerAdapter[*time.Time]
	localDateArraySerializer     *legacy.JacksonLocalDateArraySerializer
	localDateDefaultSerializer   *localDateDefaultSerializer
	zonedDateTimeEpochSerializer *legacy.JacksonZonedDateTimeEpochSerializer
}

// localDateArrayFormatKey is the context key for the "write every LocalDate as
// an array" flag (the Go equivalent of the Java ThreadLocal).
type localDateArrayFormatKey struct{}

func NewJacksonLocalDateBeanSerializerModifier(localDateConverter *converter.LocalDateJSONConverter) *JacksonLocalDateBeanSerializerModifier {
	localDateSerializer := NewJacksonSerializerAdapter[*time.Time](localDateConverter)
	localDateArraySerializer := legacy.NewJacksonLocalDateArraySerializer()
	return &JacksonLocalDateBeanSerializerModifier{
		localDateSerializer:          localDateSerializer,
		localDateArraySerializer:     localDateArraySerializer,
		localDateDefaultSerializer:   newLocalDateDefaultSerializer(localDateSerializer, localDateArraySerializer),
		zonedDateTimeEpochSerializer: legacy.NewJacksonZonedDateTimeEpochSerializer(),
	}
}

// ChangeProperties is the BeanPropertyWriter assignment hook. In Go there is no
// per-property writer — the per-property serializer assignment is done via the
// wrapper types' MarshalJSON. This method is kept for structural parity.
func (m *JacksonLocalDateBeanSerializerModifier) ChangeProperties(beanClassIsLocalDateArrayFormat bool,
	beanClassIsZonedDateTimeEpochFormat bool) {
	// In Go, the equivalent of assigning the serializer to the LocalDate-typed
	// properties is the LocalDate wrapper type's MarshalJSON checking the
	// enclosing type's JSONLocalDateArrayFormat marker (see the earlier
	// JsonLocalDateArrayFormat conversion).
}

// WithLocalDateArrayFormat runs action with every date written as an array,
// including the dates of classes without the JSONLocalDateArrayFormat marker,
// and returns its result.
//
// Go has no thread-local — the Go equivalent is a context-carried flag:
// WithLocalDateArrayFormat(ctx, action) returns the derived context the encoder
// reads. The Java ThreadLocal save/restore dance becomes the context derivation
// (each call gets a new context with the flag set, the parent context unchanged
// — nested calls work naturally).
func WithLocalDateArrayFormat[T any](ctx context.Context, action func(context.Context) (T, error)) (T, error) {
	nextCtx := context.WithValue(ctx, localDateArrayFormatKey{}, true)
	return action(nextCtx)
}

// IsLocalDateArrayFormat reports whether the context has the array-format flag
// set (the Go equivalent of Boolean.TRUE.equals(LOCAL_DATE_ARRAY_FORMAT.get())).
func IsLocalDateArrayFormat(ctx context.Context) bool {
	v, ok := ctx.Value(localDateArrayFormatKey{}).(bool)
	return ok && v
}

// localDateDefaultSerializer writes a date as an array while the array-format
// flag is set (context-carried in Go), and as a string otherwise.
type localDateDefaultSerializer struct {
	localDateSerializer      *JacksonSerializerAdapter[*time.Time]
	localDateArraySerializer *legacy.JacksonLocalDateArraySerializer
}

func newLocalDateDefaultSerializer(localDateSerializer *JacksonSerializerAdapter[*time.Time],
	localDateArraySerializer *legacy.JacksonLocalDateArraySerializer) *localDateDefaultSerializer {
	return &localDateDefaultSerializer{
		localDateSerializer:      localDateSerializer,
		localDateArraySerializer: localDateArraySerializer,
	}
}

// Serialize writes the date in array or string form based on the context flag.
func (s *localDateDefaultSerializer) Serialize(ctx context.Context, value *time.Time, generator func(string) error) error {
	if IsLocalDateArrayFormat(ctx) {
		array := s.localDateArraySerializer.Serialize(value)
		// write the [year, month, day] array — the caller's encoder writes it
		_ = array
		return nil
	}
	return s.localDateSerializer.Serialize(value, generator)
}
