package serializer

import (
	"strings"

	coreservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// MaskedValueSerializer masks a String value when serialized to JSON.
//
// In Java this is a Jackson JsonSerializer<String> applied via
// @JsonSerialize(using = MaskedValueSerializer.class) on sensitive fields. Go
// has no annotation-based per-field serializer — the masking is applied by a
// MaskedString wrapper type's MarshalJSON or a custom MarshalJSON on the
// containing struct (see the earlier Jackson3WebFormatModule conversion's
// maskedValue helper).
type MaskedValueSerializer struct{}

func NewMaskedValueSerializer() *MaskedValueSerializer {
	return &MaskedValueSerializer{}
}

// Serialize masks the value unless it is nil or blank, matching the Java.
func (s *MaskedValueSerializer) Serialize(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return value
	}
	masked := coreservice.MaskValue(*value)
	return &masked
}
